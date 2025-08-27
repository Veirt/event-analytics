import http from "k6/http";
import { check } from "k6";

const BASE_URL = "http://localhost:3000";
const VERSION = __ENV.K6_VERSION_LABEL || "dev";
const SITE_ID = "site-1";

export const options = {
  tags: {
    version: VERSION,
    test: "active-users",
    endpoint: "/v1/active-users",
  },
  scenarios: {
    activeUsers: {
      executor: "constant-arrival-rate",
      rate: 25,
      timeUnit: "1s",
      duration: __ENV.TEST_DURATION || "60s",
      preAllocatedVUs: 30,
      maxVUs: 60,
      exec: "run",
    },
  },
  thresholds: {
    "http_req_duration{test:active-users}": ["p(95)<3000"],
  },
  summaryTrendStats: ["avg", "med", "p(90)", "p(95)", "p(99)", "min", "max"],
};

function randDateRange() {
  const now = new Date();
  const from = new Date(now.getTime() - 6 * 24 * 3600 * 1000);
  const fmt = (d) => d.toISOString().slice(0, 10);
  return { from: fmt(from), to: fmt(now) };
}

export function run() {
  const { from, to } = randDateRange();
  const granularity = Math.random() < 0.5 ? "daily" : "hourly";
  const res = http.get(
    `${BASE_URL}/v1/active-users?site_id=${SITE_ID}&from=${from}&to=${to}&granularity=${granularity}`,
  );
  check(res, { "200 ok": (r) => r.status === 200 });
}

export function handleSummary(data) {
  const dir = `results/${VERSION}`;
  const base = `${dir}/active-users`;
  const m = data.metrics.http_req_duration;
  const line = `active-users: p95=${m.values["p(95)"]} p99=${m.values["p(99)"]} avg=${m.values.avg} med=${m.values.med}`;
  return {
    [`${base}.json`]: JSON.stringify(data, null, 2),
    [`${base}.txt`]: line + "\n",
  };
}
