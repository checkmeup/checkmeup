import type { RouteRecordRaw } from 'vue-router'

declare module 'vue-router' {
  interface RouteMeta {
    requiresAuth?: boolean
    guest?: boolean
  }
}

// Side-effect-free route table, split out from index.ts so scripts/prerender.mts
// can build its own guard-free router instance from these definitions without
// pulling in index.ts's top-level `createWebHistory()` singleton (which touches
// `window` at import time and would throw under Node) or its beforeEach/afterEach
// guards (which call auth.init() — must never fire during a build-time script
// with no backend running).
export const routes: RouteRecordRaw[] = [
  {
    path: '/',
    name: 'home',
    component: () => import('@/views/HomeView.vue'),
  },
  {
    path: '/pricing',
    name: 'pricing',
    component: () => import('@/views/PricingView.vue'),
  },
  {
    path: '/docs',
    name: 'docs',
    component: () => import('@/views/DocsView.vue'),
  },
  {
    path: '/faq',
    name: 'faq',
    component: () => import('@/views/FaqView.vue'),
  },
  {
    path: '/about',
    name: 'about',
    component: () => import('@/views/AboutView.vue'),
  },
  {
    path: '/terms',
    name: 'terms',
    component: () => import('@/views/TermsView.vue'),
  },
  {
    path: '/privacy',
    name: 'privacy',
    component: () => import('@/views/PrivacyView.vue'),
  },
  {
    path: '/refund',
    name: 'refund-policy',
    component: () => import('@/views/RefundPolicyView.vue'),
  },
  {
    path: '/tools/ssl-checker',
    name: 'ssl-checker',
    component: () => import('@/views/SSLCheckerView.vue'),
  },
  {
    path: '/tools/domain-expiry-checker',
    name: 'domain-expiry-checker',
    component: () => import('@/views/DomainExpiryCheckerView.vue'),
  },
  {
    path: '/tools/dns-lookup',
    name: 'dns-lookup',
    component: () => import('@/views/DNSLookupView.vue'),
  },
  {
    path: '/tools/cron-expression',
    name: 'cron-expression',
    component: () => import('@/views/CronExpressionView.vue'),
  },
  // One product page per monitor type (PRD marketing-pages). The type list is
  // written out here rather than read from content/monitorPages.ts, so the
  // page content stays in the view's lazy chunk.
  ...(
    [
      ['cron', '/cron-monitoring'],
      ['uptime', '/uptime-monitoring'],
      ['ssl', '/ssl-monitoring'],
      ['domain', '/domain-expiry-monitoring'],
      ['port', '/port-monitoring'],
      ['dns', '/dns-monitoring'],
    ] as const
  ).map(
    ([type, path]): RouteRecordRaw => ({
      path,
      name: `${type}-monitoring`,
      component: () => import('@/views/MonitorTypeView.vue'),
      props: { type },
    }),
  ),
  // "<tool> alternative" pages (PRD marketing-pages), slugs written out for the
  // same reason as above.
  ...(['healthchecks-io', 'uptimerobot', 'cronitor'] as const).map(
    (slug): RouteRecordRaw => ({
      path: `/alternatives/${slug}`,
      name: `${slug}-alternative`,
      component: () => import('@/views/AlternativeView.vue'),
      props: { slug },
    }),
  ),
  {
    path: '/blog',
    name: 'blog',
    component: () => import('@/views/BlogView.vue'),
  },
  {
    path: '/changelog',
    name: 'changelog',
    component: () => import('@/views/ChangelogView.vue'),
  },
  {
    path: '/blog/:slug',
    name: 'blog-post',
    component: () => import('@/views/BlogPostView.vue'),
    // Resolve the post before the view mounts, so its first render already
    // has the article (see loadedPost). Imported here, not at the top, to
    // keep the posts module out of the main bundle.
    beforeEnter: async (to) => {
      const { getPost } = await import('@/blog/posts')
      await getPost(to.params.slug as string)
    },
  },
  {
    path: '/sign-in',
    name: 'sign-in',
    component: () => import('@/views/SignInView.vue'),
    meta: { guest: true },
  },
  {
    path: '/sign-up',
    name: 'sign-up',
    component: () => import('@/views/SignUpView.vue'),
    meta: { guest: true },
  },
  {
    path: '/forgot-password',
    name: 'forgot-password',
    component: () => import('@/views/ForgotPasswordView.vue'),
    meta: { guest: true },
  },
  {
    path: '/reset-password',
    name: 'reset-password',
    component: () => import('@/views/ResetPasswordView.vue'),
    meta: { guest: true },
  },
  {
    path: '/dashboard',
    name: 'dashboard',
    component: () => import('@/views/DashboardView.vue'),
    meta: { requiresAuth: true },
  },
  {
    // Every monitor type in one list; the old per-type list URLs below
    // redirect here with their type preselected as a filter.
    path: '/monitors',
    name: 'monitors',
    component: () => import('@/views/MonitorListView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/monitors/cron',
    name: 'cron-monitors',
    redirect: { name: 'monitors', query: { type: 'cron' } },
  },
  {
    path: '/monitors/cron/new',
    name: 'cron-monitor-create',
    component: () => import('@/views/CronMonitorCreateView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/monitors/cron/:id',
    name: 'cron-monitor-detail',
    component: () => import('@/views/CronMonitorDetailView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/monitors/cron/:id/edit',
    name: 'cron-monitor-edit',
    component: () => import('@/views/CronMonitorEditView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/monitors/uptime',
    name: 'uptime-monitors',
    redirect: { name: 'monitors', query: { type: 'uptime' } },
  },
  {
    path: '/monitors/uptime/new',
    name: 'uptime-monitor-create',
    component: () => import('@/views/UptimeMonitorCreateView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/monitors/uptime/:id',
    name: 'uptime-monitor-detail',
    component: () => import('@/views/UptimeMonitorDetailView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/monitors/uptime/:id/edit',
    name: 'uptime-monitor-edit',
    component: () => import('@/views/UptimeMonitorEditView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/monitors/ssl',
    name: 'ssl-monitors',
    redirect: { name: 'monitors', query: { type: 'ssl' } },
  },
  {
    path: '/monitors/ssl/new',
    name: 'ssl-monitor-create',
    component: () => import('@/views/SSLMonitorCreateView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/monitors/ssl/:id',
    name: 'ssl-monitor-detail',
    component: () => import('@/views/SSLMonitorDetailView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/monitors/ssl/:id/edit',
    name: 'ssl-monitor-edit',
    component: () => import('@/views/SSLMonitorEditView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/monitors/domain',
    name: 'domain-monitors',
    redirect: { name: 'monitors', query: { type: 'domain' } },
  },
  {
    path: '/monitors/domain/new',
    name: 'domain-monitor-create',
    component: () => import('@/views/DomainMonitorCreateView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/monitors/domain/:id',
    name: 'domain-monitor-detail',
    component: () => import('@/views/DomainMonitorDetailView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/monitors/domain/:id/edit',
    name: 'domain-monitor-edit',
    component: () => import('@/views/DomainMonitorEditView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/monitors/port',
    name: 'port-monitors',
    redirect: { name: 'monitors', query: { type: 'port' } },
  },
  {
    path: '/monitors/port/new',
    name: 'port-monitor-create',
    component: () => import('@/views/PortMonitorCreateView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/monitors/port/:id',
    name: 'port-monitor-detail',
    component: () => import('@/views/PortMonitorDetailView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/monitors/port/:id/edit',
    name: 'port-monitor-edit',
    component: () => import('@/views/PortMonitorEditView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/monitors/dns',
    name: 'dns-monitors',
    redirect: { name: 'monitors', query: { type: 'dns' } },
  },
  {
    path: '/monitors/dns/new',
    name: 'dns-monitor-create',
    component: () => import('@/views/DNSMonitorCreateView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/monitors/dns/:id',
    name: 'dns-monitor-detail',
    component: () => import('@/views/DNSMonitorDetailView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/monitors/dns/:id/edit',
    name: 'dns-monitor-edit',
    component: () => import('@/views/DNSMonitorEditView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/status-pages',
    name: 'status-pages',
    component: () => import('@/views/StatusPageListView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/status-pages/new',
    name: 'status-page-create',
    component: () => import('@/views/StatusPageCreateView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/status-pages/:id',
    name: 'status-page-detail',
    component: () => import('@/views/StatusPageDetailView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/status-pages/:id/edit',
    name: 'status-page-edit',
    component: () => import('@/views/StatusPageEditView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/projects',
    name: 'projects',
    component: () => import('@/views/ProjectListView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/maintenance',
    name: 'maintenance',
    component: () => import('@/views/MaintenanceWindowListView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/maintenance/new',
    name: 'maintenance-create',
    component: () => import('@/views/MaintenanceWindowCreateView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/maintenance/:id/edit',
    name: 'maintenance-edit',
    component: () => import('@/views/MaintenanceWindowEditView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/incidents',
    name: 'incidents',
    component: () => import('@/views/IncidentListView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/incidents/new',
    name: 'incidents-create',
    component: () => import('@/views/IncidentCreateView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/incidents/:id',
    name: 'incident-detail',
    component: () => import('@/views/IncidentDetailView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/billing',
    name: 'billing',
    component: () => import('@/views/BillingView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/settings',
    name: 'settings',
    component: () => import('@/views/SettingsView.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/accept-terms',
    name: 'accept-terms',
    component: () => import('@/views/AcceptTermsView.vue'),
    meta: { requiresAuth: true },
  },
  // Back from Google or GitHub, signed in (PRD accounts): on to the hand-off.
  {
    path: '/auth/complete',
    name: 'auth-complete',
    component: () => import('@/views/AuthCompleteView.vue'),
    meta: { requiresAuth: true },
  },
  // Catch-all — must stay last so every named route above matches first.
  {
    path: '/:pathMatch(.*)*',
    name: 'not-found',
    component: () => import('@/views/NotFoundView.vue'),
  },
]
