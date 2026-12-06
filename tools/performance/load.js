import http from 'k6/http';
import exec from 'k6/execution';
import { Counter, Rate, Trend } from 'k6/metrics';

const mode = __ENV.MODE || 'create';
const rate = Number(__ENV.RATE || 100);
const seconds = Number(__ENV.SECONDS || 30);
const root = 'http://app:8080';
const params = { headers: { Authorization: 'Bearer simulator-dev-token', 'Content-Type': 'application/json' }, timeout: '6s' };
const body = JSON.stringify({ calendario: { expiracao: 86400 }, chave: '123e4567-e12b-12d1-a456-426655440000', valor: { original: '10.00' } });
const started = new Counter('transactions_started');
const completed = new Counter('transactions_completed');
const failed = new Rate('transaction_failed');
const requests = new Counter('measured_requests');
const successes = new Counter('successful_requests');
const requestFailed = new Rate('measured_request_failed');
const latency = new Trend('request_latency', true);
const successLatency = new Trend('successful_request_latency', true);
const transactionLatency = new Trend('transaction_latency', true);
const successTransactionLatency = new Trend('successful_transaction_latency', true);
const ops = ['create', 'pay', 'get_pix', 'refund', 'complete_refund', 'get_cob'];
const thresholds = {};
for (const op of (mode === 'create' ? ['create'] : ops)) thresholds[`request_latency{op:${op}}`] = ['p(99)<60000'];

export const options = {
  scenarios: { load: { executor: 'constant-arrival-rate', rate, timeUnit: '1s', duration: `${seconds}s`, preAllocatedVUs: Number(__ENV.PREALLOCATED_VUS || 128), maxVUs: Number(__ENV.MAX_VUS || 512), gracefulStop: '45s' } },
  summaryTrendStats: ['min', 'avg', 'p(10)', 'p(25)', 'p(50)', 'p(75)', 'p(90)', 'p(95)', 'p(99)', 'p(99.9)', 'max'],
  discardResponseBodies: true,
  thresholds,
  systemTags: ['status', 'method', 'name', 'scenario', 'expected_response'],
};

export function setup() {
  if (mode !== 'lifecycle') return;
  const res = http.put(`${root}/webhook/123e4567-e12b-12d1-a456-426655440000`, JSON.stringify({ webhookUrl: 'http://sink:9000/webhook' }), { ...params, tags: { name: 'setup_webhook' } });
  if (res.status !== 200) throw new Error(`Webhook setup failed: ${res.status}`);
}

function request(method, path, value, expected, op, responseBody = false) {
  const res = http.request(method, root + path, value, { ...params, responseType: responseBody ? 'text' : 'none', tags: { name: op } });
  const ok = res.status === expected;
  requests.add(1);
  successes.add(ok ? 1 : 0);
  requestFailed.add(!ok);
  latency.add(res.timings.duration, { op });
  if (ok) successLatency.add(res.timings.duration);
  return res;
}

export default function () {
  started.add(1);
  const start = Date.now();
  let ok = false;
  try {
    const created = request('POST', '/cob', body, 201, 'create', mode === 'lifecycle');
    if (created.status !== 201) return;
    if (mode === 'create') { ok = true; return; }
    const txid = created.json('txid');
    if (!txid) return;
    const e2eid = __ENV.RUN_ID.padStart(16, '0').slice(-16) + exec.scenario.iterationInTest.toString(16).padStart(16, '0');
    if (request('POST', `/simulator/cob/${txid}/pagar`, JSON.stringify({ endToEndId: e2eid }), 201, 'pay').status !== 201) return;
    if (request('GET', `/pix/${e2eid}`, null, 200, 'get_pix').status !== 200) return;
    if (request('PUT', `/pix/${e2eid}/devolucao/perf`, '{"valor":"1.00","natureza":"ORIGINAL"}', 201, 'refund').status !== 201) return;
    if (request('PATCH', `/simulator/pix/${e2eid}/devolucao/perf`, '{"status":"DEVOLVIDO"}', 200, 'complete_refund').status !== 200) return;
    if (request('GET', `/cob/${txid}`, null, 200, 'get_cob').status !== 200) return;
    ok = true;
  } finally {
    failed.add(!ok);
    const elapsed = Date.now() - start;
    transactionLatency.add(elapsed);
    if (ok) { completed.add(1); successTransactionLatency.add(elapsed); }
  }
}

export function handleSummary(data) {
  data.configuration = { mode, rate, seconds, preAllocatedVUs: Number(__ENV.PREALLOCATED_VUS || 128), maxVUs: Number(__ENV.MAX_VUS || 512) };
  const path = `/results/${__ENV.PHASE || 'stage'}.json`;
  return { [path]: JSON.stringify(data, null, 2), stdout: JSON.stringify({ phase: __ENV.PHASE, completed: data.metrics.transactions_completed, failed: data.metrics.transaction_failed, latency: data.metrics.request_latency }) + '\n' };
}
