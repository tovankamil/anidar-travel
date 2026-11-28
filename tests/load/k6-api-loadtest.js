import http from 'k6/http';
import { check, sleep } from 'k6';
import { Counter, Trend } from 'k6/metrics';

const BASE_URL = __ENV.BASE_URL || 'https://anidar.tofan.my.id';
const AUTH_IDENTIFIER = __ENV.AUTH_IDENTIFIER || '';
const AUTH_PASSWORD = __ENV.AUTH_PASSWORD || '';

const healthLatency = new Trend('anidar_health_duration_ms');
const packagesLatency = new Trend('anidar_packages_duration_ms');
const successCounter = new Counter('anidar_successful_requests');

export const options = {
  scenarios: {
    public_read_ramp: {
      executor: 'ramping-vus',
      exec: 'publicReadFlow',
      startVUs: 0,
      stages: [
        { duration: '15s', target: 50 },
        { duration: '30s', target: 150 },
        { duration: '15s', target: 150 },
        { duration: '15s', target: 0 },
      ],
      gracefulRampDown: '5s',
    },
    ...(AUTH_IDENTIFIER && AUTH_PASSWORD
      ? {
          authenticated_api_load: {
            executor: 'ramping-vus',
            exec: 'authenticatedApiFlow',
            startVUs: 0,
            stages: [
              { duration: '15s', target: 30 },
              { duration: '30s', target: 100 },
              { duration: '15s', target: 0 },
            ],
            gracefulRampDown: '5s',
          },
        }
      : {}),
  },
  thresholds: {
    http_req_failed: ['rate<0.01'],
    http_req_duration: ['p(95)<300', 'p(99)<800'],
    anidar_health_duration_ms: ['p(95)<250'],
  },
};

export function setup() {
  if (!AUTH_IDENTIFIER || !AUTH_PASSWORD) {
    return { token: null };
  }

  const res = http.post(
    `${BASE_URL}/api/v1/auth/login`,
    JSON.stringify({ identifier: AUTH_IDENTIFIER, password: AUTH_PASSWORD }),
    { headers: { 'Content-Type': 'application/json' } }
  );

  check(res, {
    'setup login status 200': (r) => r.status === 200,
  });

  let token = null;
  try {
    token = res.json('data.tokens.access_token');
  } catch {
    token = null;
  }
  return { token };
}

export function publicReadFlow() {
  const healthRes = http.get(`${BASE_URL}/health`);
  healthLatency.add(healthRes.timings.duration);
  const okHealth = check(healthRes, {
    'health status 200': (r) => r.status === 200,
    'health db up': (r) => r.body && r.body.includes('"status":"up"'),
  });
  if (okHealth) successCounter.add(1);

  const summaryRes = http.get(`${BASE_URL}/api/v1/system/summary`);
  const okSummary = check(summaryRes, {
    'system summary status 200': (r) => r.status === 200,
  });
  if (okSummary) successCounter.add(1);

  sleep(0.3);
}

export function authenticatedApiFlow(data) {
  if (!data || !data.token) {
    sleep(0.5);
    return;
  }

  const headers = {
    Authorization: `Bearer ${data.token}`,
    'Content-Type': 'application/json',
  };

  const pkgRes = http.get(`${BASE_URL}/api/v1/packages`, { headers });
  packagesLatency.add(pkgRes.timings.duration);
  const okPkg = check(pkgRes, {
    'packages status 200': (r) => r.status === 200,
  });
  if (okPkg) successCounter.add(1);

  const meRes = http.get(`${BASE_URL}/api/v1/auth/me`, { headers });
  const okMe = check(meRes, {
    'auth/me status 200': (r) => r.status === 200,
  });
  if (okMe) successCounter.add(1);

  sleep(0.4);
}
