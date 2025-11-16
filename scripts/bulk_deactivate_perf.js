import http from 'k6/http';
import { check, sleep } from 'k6';
import { Trend } from 'k6/metrics';
import { textSummary } from 'https://jslib.k6.io/k6-summary/0.0.3/index.js';

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const deactivateLatency = new Trend('bulk_deactivate_latency_ms');

export const options = {
  vus: 1,
  iterations: 1,
  thresholds: {
    bulk_deactivate_latency_ms: ['p(95)<100'], // цель < 100ms
    http_req_failed: ['rate<0.001'],
  },
};

function upsertTeam(teamName, members) {
  const res = http.post(`${BASE_URL}/team/add`, JSON.stringify({
    team_name: teamName,
    members,
  }), { headers: { 'Content-Type': 'application/json' } });
  check(res, { 'team add 2xx': r => r.status >= 200 && r.status < 300 });
}

function createPR(prId, authorId, name) {
  const res = http.post(`${BASE_URL}/pullRequest/create`, JSON.stringify({
    pull_request_id: prId,
    pull_request_name: name,
    author_id: authorId,
  }), { headers: { 'Content-Type': 'application/json' } });
  check(res, { 'pr create 201': r => r.status === 201 });
}

export function setup() {
  // seed: одна команда backend с 10 пользователями, автор u0, остальные активные
  const members = [];
  for (let i = 0; i < 10; i++) {
    members.push({ user_id: `bd-u${i}`, username: `User_${i}`, is_active: true });
  }
  const ts = Date.now();
  const teamName = `bd-backend-${ts}`;
  upsertTeam(teamName, members);
  // создать 8 открытых PR от bd-u0, чтобы были ревьюверы из этой команды
  for (let i = 0; i < 8; i++) {
    createPR(`bd-pr-${ts}-${i}`, 'bd-u0', `Bulk PR ${i}`);
  }
  return { teamName };
}

export default function (data) {
  // измеряем POST /team/deactivateMembers
  const start = Date.now();
  const res = http.post(`${BASE_URL}/team/deactivateMembers`,
    JSON.stringify({ team_name: data.teamName }),
    { headers: { 'Content-Type': 'application/json' } });
  const dur = Date.now() - start;
  deactivateLatency.add(dur);

  check(res, {
    'bulk deactivate 200': r => r.status === 200,
  });
  sleep(0.2);
}

export function handleSummary(data) {
  const summary = {
    latency_p95_ms: Number(data.metrics.bulk_deactivate_latency_ms.values['p(95)']?.toFixed(2) || 0),
    thresholds: {
      latency_p95_ms_lt_100: (data.metrics.bulk_deactivate_latency_ms.values['p(95)'] || 0) < 100,
    },
  };
  return {
    'stdout': textSummary(data, { indent: ' ', enableColors: true }),
    '/scripts/bulk_deactivate_summary.json': JSON.stringify(summary, null, 2),
  };
}


