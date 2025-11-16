import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate, Counter } from 'k6/metrics';
import { textSummary } from 'https://jslib.k6.io/k6-summary/0.0.3/index.js';

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

// minimal metrics
export const httpErrors = new Rate('http_errors');           // system 5xx
export const business409 = new Counter('business_409');      // domain conflicts

// baseline: 5 RPS, 90s
export const options = {
  scenarios: {
    baseline: {
      executor: 'constant-arrival-rate',
      rate: 5,
      timeUnit: '1s',
      duration: '90s',
      preAllocatedVUs: 10,
      maxVUs: 20,
    },
  },
  thresholds: {
    http_req_duration: ['p(95)<300'],
    http_errors: ['rate<0.001'],
  },
};

// test data
const TEAMS = 10;
const USERS_PER_TEAM = 20;
const INACTIVE_RATIO = 0.2;

export function setup() {
  // seed data: teams and users
  for (let t = 0; t < TEAMS; t++) {
    const teamName = `team-${t}`;
    const members = [];
    for (let u = 0; u < USERS_PER_TEAM; u++) {
      const uid = `u-${t}-${u}`;
      const isActive = Math.random() >= INACTIVE_RATIO;
      members.push({ user_id: uid, username: `User_${t}_${u}`, is_active: isActive });
    }
    const payload = JSON.stringify({ team_name: teamName, members });
    const res = http.post(`${BASE_URL}/team/add`, payload, {
      headers: { 'Content-Type': 'application/json' },
    });
    check(res, { 'team add ok': r => r.status === 201 || r.status === 400 });
  }
  return {};
}

function pickUserId() {
  const t = Math.floor(Math.random() * TEAMS);
  const u = Math.floor(Math.random() * USERS_PER_TEAM);
  return `u-${t}-${u}`;
}

let prPool = []; // created PR ids to use for reassign/merge

export default function () {
  // weights: 50% create, 20% merge, 20% reassign, 10% getReview
  const r = Math.random();
  if (r < 0.5) {
    doCreate();
  } else if (r < 0.7) {
    doMerge();
  } else if (r < 0.9) {
    doReassign();
  } else {
    doGetUserReviews();
  }
  sleep(0.15);
}

function doCreate() {
  const author_id = pickUserId();
  const id = `pr-${__VU}-${__ITER}-${Date.now()}`;
  const body = JSON.stringify({
    pull_request_id: id,
    pull_request_name: `Feature ${id}`,
    author_id,
  });
  const res = http.post(`${BASE_URL}/pullRequest/create`, body, {
    headers: { 'Content-Type': 'application/json' },
  });
  if (res.status >= 400) {
    httpErrors.add(res.status >= 500 ? 1 : 0);
  } else {
    prPool.push(id);
    if (prPool.length > 400) prPool.shift();
  }
}

function doMerge() {
  if (prPool.length === 0) return;
  const pr = prPool[Math.floor(Math.random() * prPool.length)];
  const res = http.post(`${BASE_URL}/pullRequest/merge`, JSON.stringify({ pull_request_id: pr }), {
    headers: { 'Content-Type': 'application/json' },
  });
  if (res.status >= 500) httpErrors.add(1);
}

function doReassign() {
  if (prPool.length === 0) return;
  const pr = prPool[Math.floor(Math.random() * prPool.length)];
  const old_user_id = pickUserId();
  const res = http.post(`${BASE_URL}/pullRequest/reassign`,
    JSON.stringify({ pull_request_id: pr, old_user_id }),
    { headers: { 'Content-Type': 'application/json' } });
  if (res.status >= 500) httpErrors.add(1);
  if (res.status === 409) business409.add(1);
}

function doGetUserReviews() {
  const user_id = pickUserId();
  const res = http.get(`${BASE_URL}/users/getReview?user_id=${user_id}`);
  if (res.status >= 500) httpErrors.add(1);
}

export function handleSummary(data) {
  const httpReqs = data.metrics.http_reqs?.values?.rate || 0; // req/s
  const p95 = data.metrics.http_req_duration?.values?.['p(95)'] || 0; // ms
  const totalCount = data.metrics.http_reqs?.values?.count || 0;
  const failedCount = data.metrics.http_req_failed?.values?.count || 0;
  const business409Count = data.metrics.business_409?.values?.count || 0;
  const systemFailures = Math.max(0, failedCount - business409Count);
  const systemSuccessRate = totalCount > 0 ? 1 - systemFailures / totalCount : 1;

  const summary = {
    rps: Number(httpReqs.toFixed(3)),
    latency_p95_ms: Number(p95.toFixed(2)),
    system_success_rate: Number(systemSuccessRate.toFixed(5)),
    thresholds: {
      latency_p95_ms_lt_300: p95 < 300,
      system_success_rate_ge_0_999: systemSuccessRate >= 0.999,
    },
  };

  return {
    'stdout': textSummary(data, { indent: ' ', enableColors: true }),
    '/scripts/load_test_summary.json': JSON.stringify(summary, null, 2),
  };
}
