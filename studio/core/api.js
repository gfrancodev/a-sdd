// The only module that talks to the server. Every path is same origin; in snapshot mode
// nothing leaves the page at all.

import { secretsKnown } from './sanitizer.js';

const snapshot = globalThis.__ASDD_SNAPSHOT__ ?? null;

export const isSnapshot = snapshot !== null;

export class ApiError extends Error {
  constructor(entry, status) {
    super(entry?.message ?? 'The request failed.');
    this.name = 'ApiError';
    this.identifier = entry?.identifier ?? 'REQUEST_FAILED';
    this.code = entry?.code ?? 0;
    this.detail = entry?.detail ?? '';
    this.status = status ?? 0;
  }
}

function fromSnapshot(path, kind) {
  const value = snapshot[path] ?? snapshot[decodeURIComponent(path)];
  if (value === undefined) throw new ApiError({ identifier: 'NOT_IN_SNAPSHOT', message: 'This report does not include the resource.', detail: path }, 404);
  if (value && typeof value === 'object' && value.error) throw new ApiError(value.error, 409);
  if (kind === 'text') return typeof value === 'string' ? value : JSON.stringify(value);
  return typeof value === 'string' ? JSON.parse(value) : value;
}

async function failure(response) {
  const body = await response.json().catch(() => null);
  return new ApiError(body?.error ?? { message: `The server answered ${response.status}.` }, response.status);
}

async function request(path, kind) {
  if (isSnapshot) return fromSnapshot(path, kind);
  let response;
  try {
    response = await fetch(path, {
      headers: { Accept: kind === 'text' ? 'application/xml' : 'application/json' },
      credentials: 'same-origin',
      cache: 'no-store',
    });
  } catch {
    throw new ApiError({ identifier: 'SERVER_UNREACHABLE', message: 'The Studio server did not answer.', detail: path }, 0);
  }
  if (!response.ok) throw await failure(response);
  return kind === 'text' ? response.text() : response.json();
}

export const getJson = (path) => request(path, 'json');
// A document is handed over only after the names the glossary marks as secret are known.
export async function getText(path) {
  const text = await request(path, 'text');
  await secretsKnown();
  return text;
}

export async function postJson(path, body, token) {
  if (isSnapshot) throw new ApiError({ identifier: 'STUDIO_READ_ONLY', message: 'A report cannot write.' }, 403);
  let response;
  try {
    response = await fetch(path, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Accept: 'application/json', 'X-ASDD-Token': token ?? '' },
      credentials: 'same-origin',
      body: JSON.stringify(body ?? {}),
    });
  } catch {
    throw new ApiError({ identifier: 'SERVER_UNREACHABLE', message: 'The Studio server did not answer.', detail: path }, 0);
  }
  if (!response.ok) throw await failure(response);
  return response.json();
}

const encodePath = (path) => String(path).split('/').map(encodeURIComponent).join('/');

export const paths = {
  session: '/api/v1/session',
  status: '/api/v1/status',
  demands: '/api/v1/demands',
  demand: (demand) => `/api/v1/demands/${encodeURIComponent(demand)}`,
  tasks: (demand) => `/api/v1/demands/${encodeURIComponent(demand)}/tasks`,
  evidence: (demand) => `/api/v1/demands/${encodeURIComponent(demand)}/evidence`,
  evidenceItem: (demand, evidence) => `/api/v1/demands/${encodeURIComponent(demand)}/evidence/${encodeURIComponent(evidence)}`,
  demandMetrics: (demand) => `/api/v1/demands/${encodeURIComponent(demand)}/metrics`,
  decisions: (demand) => `/api/v1/demands/${encodeURIComponent(demand)}/decisions`,
  resolveDecision: (demand, decision) => `/api/v1/demands/${encodeURIComponent(demand)}/decisions/${encodeURIComponent(decision)}/resolve`,
  trace: (demand) => `/api/v1/demands/${encodeURIComponent(demand)}/trace`,
  checkpoint: (demand) => `/api/v1/demands/${encodeURIComponent(demand)}/checkpoint`,
  governance: '/api/v1/governance',
  questions: '/api/v1/governance/questions',
  answerQuestion: (question) => `/api/v1/governance/questions/${encodeURIComponent(question)}/answer`,
  delegateQuestion: (question) => `/api/v1/governance/questions/${encodeURIComponent(question)}/delegate`,
  hooks: '/api/v1/hooks',
  gates: '/api/v1/gates',
  capabilities: '/api/v1/capabilities',
  skills: '/api/v1/skills',
  mcpServers: '/api/v1/mcp/servers',
  mcpTools: '/api/v1/mcp/tools',
  agents: '/api/v1/agents',
  workspace: '/api/v1/workspace',
  environment: '/api/v1/environment',
  metrics: '/api/v1/metrics',
  // Proposed, not in the contract yet: the transition log. Views work without it.
  audit: '/api/v1/audit',
  captures: '/api/v1/network/captures',
  capture: (capture) => `/api/v1/network/captures/${encodeURIComponent(capture)}`,
  captureRequests: (capture) => `/api/v1/network/captures/${encodeURIComponent(capture)}/requests`,
  captureRequest: (capture, request) => `/api/v1/network/captures/${encodeURIComponent(capture)}/requests/${encodeURIComponent(request)}`,
  captureWaterfall: (capture) => `/api/v1/network/captures/${encodeURIComponent(capture)}/waterfall`,
  compareCaptures: (before, after) => `/api/v1/network/compare?before=${encodeURIComponent(before)}&after=${encodeURIComponent(after)}`,
  debugStrategies: '/api/v1/debug/strategies',
  debugSessions: (demand) => `/api/v1/demands/${encodeURIComponent(demand)}/debug`,
  debugSession: (demand, session) => `/api/v1/demands/${encodeURIComponent(demand)}/debug/${encodeURIComponent(session)}`,
  documents: (scope) => `/api/v1/documents?scope=${scope}`,
  document: (scope, path) => `/api/v1/documents/content?scope=${scope}&path=${encodePath(path)}`,
  glossary: '/api/v1/glossary',
  renderers: '/api/v1/renderers',
  events: '/api/v1/events',
};
