import { api } from './client'

export interface CronMonitor {
  id: string
  name: string
  schedule: string
  // The schedule in plain English, as the cron explainer words it.
  scheduleDescription: string
  gracePeriodMins: number
  pingToken: string
  pingUrl: string
  status: 'waiting' | 'up' | 'down' | 'paused'
  alertsEnabled: boolean
  maxAlertsPerIncident: number
  alertAfterNFailures: number
  maxDurationMins: number | null
  lastPingAt: string | null
  nextPingAt: string | null
  createdAt: string
  channelIds?: string[]
  projectId?: string | null
}

export interface CronPing {
  id: string
  receivedAt: string
  sourceIp: string
  metadata?: Record<string, string>
  runStartedAt: string | null
}

export interface CronIncident {
  id: string
  startedAt: string
  resolvedAt: string | null
}

export interface CronMonitorDetail {
  monitor: CronMonitor
  pings: CronPing[]
  incidents: CronIncident[]
}

export interface CreateCronMonitorInput {
  name: string
  schedule: string
  gracePeriodMins: number
  alertAfterNFailures: number
  maxDurationMins: number | null
  channelIds?: string[]
  // Left out: unchanged; null: no project.
  projectId?: string | null
}

export interface UpdateCronMonitorInput {
  name: string
  schedule: string
  gracePeriodMins: number
  alertsEnabled: boolean
  alertAfterNFailures: number
  maxDurationMins: number | null
  channelIds: string[]
  // Left out: unchanged; null: no project.
  projectId?: string | null
}

export type KeywordMode = 'contains' | 'not_contains'
export type HttpMethod = 'GET' | 'HEAD' | 'POST'
export type AssertionComparator =
  | 'equals'
  | 'not_equals'
  | 'contains'
  | 'greater_than'
  | 'less_than'

export interface JsonAssertion {
  path: string
  comparator: AssertionComparator
  expected: string
}

export interface UptimeMonitor {
  id: string
  name: string
  url: string
  intervalMins: number
  status: 'waiting' | 'up' | 'down' | 'paused'
  alertsEnabled: boolean
  maxAlertsPerIncident: number
  alertAfterNFailures: number
  lastCheckedAt: string | null
  createdAt: string
  uptime24h: number | null
  keyword: string | null
  keywordMode: KeywordMode
  keywordCaseSensitive: boolean
  jsonAssertions: JsonAssertion[]
  maxResponseTimeMs: number
  httpMethod: HttpMethod
  acceptedStatusCodes: number[]
  channelIds?: string[]
  projectId?: string | null
}

export interface UptimeCheck {
  id: string
  checkedAt: string
  statusCode: number | null
  responseTimeMs: number
  isUp: boolean
  failureReason: string | null
}

export interface UptimeIncident {
  id: string
  startedAt: string
  resolvedAt: string | null
}

export interface UptimeStats {
  uptime24h: number | null
  uptime7d: number | null
  uptime30d: number | null
}

export interface UptimeMonitorDetail {
  monitor: UptimeMonitor
  chartData: UptimeCheck[]
  checks: UptimeCheck[]
  incidents: UptimeIncident[]
  stats: UptimeStats
}

export interface CreateUptimeMonitorInput {
  name: string
  url: string
  intervalMins: number
  alertAfterNFailures: number
  keyword: string
  keywordMode: KeywordMode
  keywordCaseSensitive: boolean
  jsonAssertions: JsonAssertion[]
  maxResponseTimeMs: number
  httpMethod: HttpMethod
  acceptedStatusCodes: number[]
  channelIds?: string[]
  // Left out: unchanged; null: no project.
  projectId?: string | null
}

export interface UpdateUptimeMonitorInput {
  name: string
  url: string
  intervalMins: number
  alertsEnabled: boolean
  alertAfterNFailures: number
  keyword: string
  keywordMode: KeywordMode
  keywordCaseSensitive: boolean
  jsonAssertions: JsonAssertion[]
  maxResponseTimeMs: number
  httpMethod: HttpMethod
  acceptedStatusCodes: number[]
  channelIds: string[]
  // Left out: unchanged; null: no project.
  projectId?: string | null
}

export interface SSLMonitor {
  id: string
  name: string
  hostname: string
  status: 'waiting' | 'up' | 'expiring_soon' | 'expired' | 'error' | 'paused'
  alertsEnabled: boolean
  alertAfterNFailures: number
  maxAlertsPerIncident: number
  // Days before expiry it warns at, highest first (PRD expiry-thresholds).
  expiryThresholds: number[]
  expiresAt: string | null
  issuer: string | null
  errorMsg: string | null
  daysUntilExpiry: number | null
  lastCheckedAt: string | null
  createdAt: string
  channelIds?: string[]
  projectId?: string | null
}

export interface CreateSSLMonitorInput {
  name: string
  hostname: string
  // Left out: the type's default.
  expiryThresholds?: number[]
  channelIds?: string[]
  // Left out: unchanged; null: no project.
  projectId?: string | null
}

export interface UpdateSSLMonitorInput {
  name: string
  hostname: string // passed through but not shown in UI (domain changes require delete + recreate)
  alertsEnabled: boolean
  alertAfterNFailures: number
  maxAlertsPerIncident: number
  // Left out: unchanged.
  expiryThresholds?: number[]
  channelIds: string[]
  // Left out: unchanged; null: no project.
  projectId?: string | null
}

export interface DomainMonitor {
  id: string
  name: string
  domain: string
  status: 'waiting' | 'up' | 'expiring_soon' | 'expired' | 'error' | 'paused'
  alertsEnabled: boolean
  alertAfterNFailures: number
  maxAlertsPerIncident: number
  // Days before expiry it warns at, highest first (PRD expiry-thresholds).
  expiryThresholds: number[]
  expiresAt: string | null
  registrar: string | null
  errorMsg: string | null
  daysUntilExpiry: number | null
  lastCheckedAt: string | null
  createdAt: string
  channelIds?: string[]
  projectId?: string | null
}

export interface CreateDomainMonitorInput {
  name: string
  domain: string
  // Left out: the type's default.
  expiryThresholds?: number[]
  channelIds?: string[]
  // Left out: unchanged; null: no project.
  projectId?: string | null
}

export interface UpdateDomainMonitorInput {
  name: string
  domain: string // passed through but not shown in UI (domain changes require delete + recreate)
  alertsEnabled: boolean
  alertAfterNFailures: number
  maxAlertsPerIncident: number
  // Left out: unchanged.
  expiryThresholds?: number[]
  channelIds: string[]
  // Left out: unchanged; null: no project.
  projectId?: string | null
}

export type ExpectedState = 'open' | 'closed'

export interface PortMonitor {
  id: string
  name: string
  host: string
  port: number
  expectedState: ExpectedState
  intervalMins: number
  status: 'waiting' | 'up' | 'down' | 'paused'
  alertsEnabled: boolean
  maxAlertsPerIncident: number
  alertAfterNFailures: number
  lastCheckedAt: string | null
  createdAt: string
  uptime24h: number | null
  channelIds?: string[]
  projectId?: string | null
}

export interface PortCheck {
  id: string
  checkedAt: string
  responseTimeMs: number
  isUp: boolean
  failureReason: string | null
}

export interface PortIncident {
  id: string
  startedAt: string
  resolvedAt: string | null
}

export interface PortStats {
  uptime24h: number | null
  uptime7d: number | null
  uptime30d: number | null
}

export interface PortMonitorDetail {
  monitor: PortMonitor
  chartData: PortCheck[]
  checks: PortCheck[]
  incidents: PortIncident[]
  stats: PortStats
}

export interface CreatePortMonitorInput {
  name: string
  host: string
  port: number
  expectedState: ExpectedState
  intervalMins: number
  alertAfterNFailures: number
  channelIds?: string[]
  // Left out: unchanged; null: no project.
  projectId?: string | null
}

export interface UpdatePortMonitorInput {
  name: string
  host: string
  port: number
  expectedState: ExpectedState
  intervalMins: number
  alertsEnabled: boolean
  alertAfterNFailures: number
  channelIds: string[]
  // Left out: unchanged; null: no project.
  projectId?: string | null
}

export type DNSRecordType = 'A' | 'AAAA' | 'CNAME' | 'MX' | 'TXT' | 'NS'

export interface DNSMonitor {
  id: string
  name: string
  hostname: string
  recordType: DNSRecordType
  expectedValue: string | null
  baselineCaptured: boolean
  lastResolvedValue: string | null
  intervalMins: number
  status: 'waiting' | 'up' | 'down' | 'paused'
  alertsEnabled: boolean
  maxAlertsPerIncident: number
  alertAfterNFailures: number
  lastCheckedAt: string | null
  createdAt: string
  uptime24h: number | null
  channelIds?: string[]
  projectId?: string | null
}

export interface DNSCheck {
  id: string
  checkedAt: string
  responseTimeMs: number
  isUp: boolean
  resolvedValue: string | null
  failureReason: string | null
}

export interface DNSIncident {
  id: string
  startedAt: string
  resolvedAt: string | null
}

export interface DNSStats {
  uptime24h: number | null
  uptime7d: number | null
  uptime30d: number | null
}

export interface DNSMonitorDetail {
  monitor: DNSMonitor
  chartData: DNSCheck[]
  checks: DNSCheck[]
  incidents: DNSIncident[]
  stats: DNSStats
}

export interface CreateDNSMonitorInput {
  name: string
  hostname: string
  recordType: DNSRecordType
  expectedValue?: string
  intervalMins: number
  alertAfterNFailures: number
  channelIds?: string[]
  // Left out: unchanged; null: no project.
  projectId?: string | null
}

export interface UpdateDNSMonitorInput {
  name: string
  hostname: string
  recordType: DNSRecordType
  expectedValue: string
  intervalMins: number
  alertsEnabled: boolean
  alertAfterNFailures: number
  channelIds: string[]
  // Left out: unchanged; null: no project.
  projectId?: string | null
}

// One tick per hour over the last `hours`, oldest first: 'up' when every
// check passed, 'down' when any failed, null when none ran. SSL and domain
// monitors are checked once a day: each hour takes its day's status, 'warn'
// when expiring soon, from the hour they were created (PRD expiry-history).
export interface CheckHistory {
  hours: number
  monitors: {
    type: 'cron' | 'uptime' | 'port' | 'dns' | 'ssl' | 'domain'
    id: string
    ticks: ('up' | 'warn' | 'down' | null)[]
  }[]
}

export const monitorsApi = {
  checkHistory: () => api.get<CheckHistory>('/api/v1/monitors/check-history'),
  listCron: () => api.get<CronMonitor[]>('/api/v1/monitors/cron/'),
  getCron: (id: string) => api.get<CronMonitorDetail>(`/api/v1/monitors/cron/${id}/`),
  createCron: (input: CreateCronMonitorInput) =>
    api.post<CronMonitor>('/api/v1/monitors/cron/', input),
  updateCron: (id: string, input: UpdateCronMonitorInput) =>
    api.patch<CronMonitor>(`/api/v1/monitors/cron/${id}/`, input),
  pauseCron: (id: string) => api.post<CronMonitor>(`/api/v1/monitors/cron/${id}/pause`, {}),
  resumeCron: (id: string) => api.post<CronMonitor>(`/api/v1/monitors/cron/${id}/resume`, {}),
  deleteCron: (id: string) => api.delete(`/api/v1/monitors/cron/${id}/`),
  getCronPings: (id: string, page = 1) =>
    api.get<CronPing[]>(`/api/v1/monitors/cron/${id}/pings?page=${page}`),

  listSSL: () => api.get<SSLMonitor[]>('/api/v1/monitors/ssl/'),
  getSSL: (id: string) => api.get<SSLMonitor>(`/api/v1/monitors/ssl/${id}/`),
  createSSL: (input: CreateSSLMonitorInput) => api.post<SSLMonitor>('/api/v1/monitors/ssl/', input),
  updateSSL: (id: string, input: UpdateSSLMonitorInput) =>
    api.patch<SSLMonitor>(`/api/v1/monitors/ssl/${id}/`, input),
  pauseSSL: (id: string) => api.post<SSLMonitor>(`/api/v1/monitors/ssl/${id}/pause`, {}),
  resumeSSL: (id: string) => api.post<SSLMonitor>(`/api/v1/monitors/ssl/${id}/resume`, {}),
  deleteSSL: (id: string) => api.delete(`/api/v1/monitors/ssl/${id}/`),

  listDomain: () => api.get<DomainMonitor[]>('/api/v1/monitors/domain/'),
  getDomain: (id: string) => api.get<DomainMonitor>(`/api/v1/monitors/domain/${id}/`),
  createDomain: (input: CreateDomainMonitorInput) =>
    api.post<DomainMonitor>('/api/v1/monitors/domain/', input),
  updateDomain: (id: string, input: UpdateDomainMonitorInput) =>
    api.patch<DomainMonitor>(`/api/v1/monitors/domain/${id}/`, input),
  pauseDomain: (id: string) => api.post<DomainMonitor>(`/api/v1/monitors/domain/${id}/pause`, {}),
  resumeDomain: (id: string) => api.post<DomainMonitor>(`/api/v1/monitors/domain/${id}/resume`, {}),
  deleteDomain: (id: string) => api.delete(`/api/v1/monitors/domain/${id}/`),

  listUptime: () => api.get<UptimeMonitor[]>('/api/v1/monitors/uptime/'),
  getUptime: (id: string) => api.get<UptimeMonitorDetail>(`/api/v1/monitors/uptime/${id}/`),
  createUptime: (input: CreateUptimeMonitorInput) =>
    api.post<UptimeMonitor>('/api/v1/monitors/uptime/', input),
  updateUptime: (id: string, input: UpdateUptimeMonitorInput) =>
    api.patch<UptimeMonitor>(`/api/v1/monitors/uptime/${id}/`, input),
  pauseUptime: (id: string) => api.post<UptimeMonitor>(`/api/v1/monitors/uptime/${id}/pause`, {}),
  resumeUptime: (id: string) => api.post<UptimeMonitor>(`/api/v1/monitors/uptime/${id}/resume`, {}),
  deleteUptime: (id: string) => api.delete(`/api/v1/monitors/uptime/${id}/`),

  listPort: () => api.get<PortMonitor[]>('/api/v1/monitors/port/'),
  getPort: (id: string) => api.get<PortMonitorDetail>(`/api/v1/monitors/port/${id}/`),
  createPort: (input: CreatePortMonitorInput) =>
    api.post<PortMonitor>('/api/v1/monitors/port/', input),
  updatePort: (id: string, input: UpdatePortMonitorInput) =>
    api.patch<PortMonitor>(`/api/v1/monitors/port/${id}/`, input),
  pausePort: (id: string) => api.post<PortMonitor>(`/api/v1/monitors/port/${id}/pause`, {}),
  resumePort: (id: string) => api.post<PortMonitor>(`/api/v1/monitors/port/${id}/resume`, {}),
  deletePort: (id: string) => api.delete(`/api/v1/monitors/port/${id}/`),

  listDns: () => api.get<DNSMonitor[]>('/api/v1/monitors/dns/'),
  getDns: (id: string) => api.get<DNSMonitorDetail>(`/api/v1/monitors/dns/${id}/`),
  createDns: (input: CreateDNSMonitorInput) => api.post<DNSMonitor>('/api/v1/monitors/dns/', input),
  updateDns: (id: string, input: UpdateDNSMonitorInput) =>
    api.patch<DNSMonitor>(`/api/v1/monitors/dns/${id}/`, input),
  pauseDns: (id: string) => api.post<DNSMonitor>(`/api/v1/monitors/dns/${id}/pause`, {}),
  resumeDns: (id: string) => api.post<DNSMonitor>(`/api/v1/monitors/dns/${id}/resume`, {}),
  deleteDns: (id: string) => api.delete(`/api/v1/monitors/dns/${id}/`),
}
