# Summarizes kamal-proxy's request log (JSON lines on stdin) into visitors per day:
# `mise run traffic`. Prints only aggregates, no IPs or raw lines. Real people are
# nearer js_visitors (IPs that also loaded the app's JS) than visitors, which still
# includes bots that send a browser User-Agent (ADR frontend), so top pages and
# referrers count only js_visitors' pageviews. An IP signed in that day (a 200 from an
# API route behind sign-in) is a user, not a visitor, and isn't counted at all: while
# the only users are the founder's own accounts, that leaves out their own visits.
#
# Docker keeps kamal-proxy's log in one 10 MB file, about two days, and drops all of it
# when the file rotates. So cron jobs on the server (`mise run traffic-install`) append
# the last 65 minutes of the log to traffic/requests.log every hour, and after midnight
# run this with --yesterday on that file, append that day's summary as one JSON line to
# traffic/days.jsonl and delete the file. The overlapping hours repeat requests, which
# are counted once by request_id. `mise run traffic` feeds the saved lines in before the
# rest; a saved day wins over the log, whose oldest day may be cut short.
#
# Sign-up is counted on its own, since the GA4 `sign_up` event sees only those who accept the
# cookie banner: per day, the js_visitors who opened /sign-up, the IPs that sent the form
# (POST /api/v1/auth/sign-up) and its answers by status code. 201 is an account made, 400 a
# body the API refused, 409 an email already taken, 429 the limit of 5 an hour per IP, 5xx our
# fault. Opened but never sent means people leave the form; sent but not 201 means it fails
# them. An IP that signs up is signed in afterwards, so it still counts as having opened the page.
#
# Each IP that sent the form also gets its trail that UTC day, saved with the day so it outlives
# the log: the first page it loaded (with its utm_* parameters), the first other site that sent it,
# and the pages it went through in order, sign-up included. The app navigates client-side, so
# after the first load the pages come from the Referer of the API calls each page makes. No IP
# is kept; IDs in paths become :id.
import json, re, sys
from collections import Counter, defaultdict
from datetime import datetime, timedelta, timezone
from urllib.parse import parse_qsl, urlencode, urlparse

BOT = re.compile(r"bot|crawl|spider|slurp|curl|wget|python|go-http|httpclient|java/|okhttp|axios|node-fetch|"
                 r"headless|lighthouse|monitor|uptime|checkmeup|preview|facebookexternalhit|semrush|ahrefs|"
                 r"mj12|dotbot|petal|bytespider|gptbot|claude|perplexity|scan|zgrab|masscan|nmap|^$", re.I)
ASSET = re.compile(r"^/(api|assets|up)(/|$)|\.[a-z0-9]{1,5}$", re.I)
PUBLIC_API = re.compile(r"^/api/v1/(health|stats|tools|auth)(/|$)")  # the rest needs a session (server.go)

days = defaultdict(lambda: {"ips": set(), "hits": []})  # hits: (ip, path, referrer host)
js_ips = defaultdict(set)  # IPs that also loaded the app's JS: real browsers do, most fake-UA bots don't
signed_in = defaultdict(set)  # IPs with a session that day
bot_by_day = Counter()
signup_posts = defaultdict(Counter)  # day -> status code -> POSTs to sign-up
signup_ips = defaultdict(set)  # IPs that sent the sign-up form that day
trails = defaultdict(lambda: defaultdict(list))  # day -> IP -> (time, kind, value) in log order
UUID = re.compile(r"[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}", re.I)
saved = {}  # day -> summary line from traffic/days.jsonl
seen = set()  # request IDs already counted
fields, total = None, 0
for line in sys.stdin:
    line = line.strip()
    if not line.startswith("{"):
        continue
    try:
        r = json.loads(line)
    except ValueError:
        continue
    if "day" in r and "msg" not in r:
        saved[r["day"]] = r
        continue
    if r.get("msg") != "Request":
        continue
    rid = r.get("request_id") or line
    if rid in seen:
        continue
    seen.add(rid)
    total += 1
    fields = fields or sorted(r)
    day = str(r.get("time", ""))[:10]
    ua = r.get("user_agent") or ""
    path = (r.get("path") or "").split("?")[0]
    if path.startswith("/assets/") and path.endswith(".js") and not BOT.search(ua):
        js_ips[day].add(r.get("remote_addr") or r.get("client_addr"))
    if path.startswith("/api/v1/") and not PUBLIC_API.match(path) and r.get("status") == 200:
        signed_in[day].add(r.get("remote_addr") or r.get("client_addr"))
    # The Referer header is logged under a key named after it (config/deploy.yml proxy.logging).
    ref = next((v for k, v in r.items() if "referer" in k.lower()), None)
    trail = trails[day][r.get("remote_addr") or r.get("client_addr")]
    if r.get("method") == "POST" and path == "/api/v1/auth/sign-up":
        signup_posts[day][str(r.get("status"))] += 1
        signup_ips[day].add(r.get("remote_addr") or r.get("client_addr"))
    if ref:
        u = urlparse(ref)
        trail.append((r.get("time"), "page" if u.netloc == "checkmeup.net" else "from", u.path if u.netloc == "checkmeup.net" else u.netloc))
    if r.get("method") == "POST" and path == "/api/v1/auth/sign-up":  # after its page, from the Referer
        trail.append((r.get("time"), "sign-up", str(r.get("status"))))
    if r.get("method") == "GET" and r.get("status") == 200 and not ASSET.search(path):
        utm = urlencode([(k, v) for k, v in parse_qsl(r.get("query") or "") if k.startswith("utm_")])
        trail.append((r.get("time"), "load", path + ("?" + utm if utm else "")))
    if r.get("method") != "GET" or r.get("status") != 200 or ASSET.search(path):
        continue
    if BOT.search(ua):
        bot_by_day[day] += 1
        continue
    ip = r.get("remote_addr") or r.get("client_addr")
    d = days[day]
    d["ips"].add(ip)
    host = re.sub(r"^https?://([^/]+).*", r"\1", ref) if ref and "checkmeup.net" not in ref else None
    d["hits"].append((ip, path, host))


def signup_trail(events):
    events = sorted(events, key=lambda e: str(e[0]))  # stable: a page load stays before its own calls
    landing = next((v for _, kind, v in events if kind == "load"), None)
    source = next((v for _, kind, v in events if kind == "from"), None)
    steps, page = [], None
    for _, kind, v in events:
        if kind == "sign-up":
            steps.append(f"sign-up {v}")
            continue
        step = {"load": v.split("?")[0], "page": v}.get(kind)
        step = step and UUID.sub(":id", step)
        # Compared with the last page, not the last step: calls the form page makes after
        # sending it would otherwise list that page again.
        if step and step != page:
            steps.append(step)
            page = step
    sent = next(str(t) for t, kind, _ in events if kind == "sign-up")
    return {"sent": sent[11:16], "from": source, "landing": landing, "pages": steps[:40]}


def summary(day):
    d = days[day]
    ips = d["ips"] - signed_in[day]
    js = ips & js_ips[day]
    pages = Counter(path for ip, path, _ in d["hits"] if ip in js)
    refs = Counter(host for ip, _, host in d["hits"] if ip in js and host)
    views = sum(1 for ip, _, _ in d["hits"] if ip in ips)
    opened = {ip for ip, path, _ in d["hits"] if path == "/sign-up"} & js_ips[day]
    opened -= signed_in[day] - signup_ips[day]
    return {"day": day, "visitors": len(ips), "js_visitors": len(js),
            "pageviews": views, "bot_pageviews": bot_by_day[day],
            "pages": dict(pages.most_common(20)), "referrers": dict(refs.most_common(15)),
            "sign_up": {"opened": len(opened), "sent": len(signup_ips[day]),
                        "status": dict(sorted(signup_posts[day].items())),
                        "trails": sorted((signup_trail(trails[day][ip]) for ip in signup_ips[day]),
                                         key=lambda t: t["sent"])}}


if "--yesterday" in sys.argv:
    day = (datetime.now(timezone.utc) - timedelta(days=1)).date().isoformat()
    if day in days:
        print(json.dumps(summary(day)))
    sys.exit()

rows = {**{day: summary(day) for day in days}, **saved}
paths, refs = Counter(), Counter()
for row in rows.values():
    paths.update(row["pages"])
    refs.update(row["referrers"])

print(f"requests logged: {total}; saved days: {len(saved)}; fields: {fields}")
print("day         visitors  js_visitors  pageviews  bot_pageviews  source")
for day in sorted(rows):
    r = rows[day]
    src = "saved" if day in saved else "log"
    print(f"{day}  {r['visitors']:8}  {r['js_visitors']:11}  {r['pageviews']:9}  {r['bot_pageviews']:13}  {src}")
print("\ntop pages (js_visitors only):")
for p, n in paths.most_common(20):
    print(f"{n:6}  {p}")
if refs:
    print("\ntop external referrers (js_visitors only):")
    for h, n in refs.most_common(15):
        print(f"{n:6}  {h}")

# Days saved before the sign-up counts were added have none, and are left out.
signups = {day: row["sign_up"] for day, row in rows.items() if "sign_up" in row}
if signups:
    print("\nsign-up: js_visitors who opened /sign-up, IPs that sent the form, its answers by status")
    print("day         opened  sent  status")
    for day in sorted(signups):
        su = signups[day]
        status = ", ".join(f"{code}: {n}" for code, n in su["status"].items()) or "-"
        print(f"{day}  {su['opened']:6}  {su['sent']:4}  {status}")
    opened = sum(su["opened"] for su in signups.values())
    sent = sum(su["sent"] for su in signups.values())
    codes = Counter()
    for su in signups.values():
        codes.update(su["status"])
    status = ", ".join(f"{code}: {n}" for code, n in sorted(codes.items())) or "-"
    print(f"total       {opened:6}  {sent:4}  {status}")
    # Days saved before the trails were added have none.
    trails_by_day = [(day, t) for day in sorted(signups) for t in signups[day].get("trails", [])]
    if trails_by_day:
        print("\nsign-up trails: when the form was sent, the site that sent the visitor, the first page loaded, then the pages in order")
        for day, t in trails_by_day:
            print(f"{day} {t['sent']}  from {t['from'] or '-'}  landed on {t['landing'] or '-'}")
            print(f"    {' > '.join(t['pages'])}")
