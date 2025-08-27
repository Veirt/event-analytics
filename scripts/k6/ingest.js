import http from "k6/http";
import { check } from "k6";
import { Counter } from "k6/metrics";

const BASE_URL = "http://localhost:3000";
const VERSION = __ENV.K6_VERSION_LABEL || "dev";
const SITE_ID = "site-1";

export const eventsSent = new Counter("events_sent");

export const options = {
  tags: { version: VERSION, test: "ingest", endpoint: "/v1/events" },
  scenarios: {
    ingest: {
      executor: "constant-arrival-rate",
      rate: 150,
      timeUnit: "1s",
      duration: __ENV.TEST_DURATION || "60s",
      preAllocatedVUs: 100,
      maxVUs: 200,
      exec: "ingest",
    },
  },
  thresholds: {
    "http_req_duration{test:ingest}": ["p(95)<80"],
  },
  summaryTrendStats: ["avg", "med", "p(90)", "p(95)", "p(99)", "min", "max"],
};

function randStr(n) {
  return Math.random()
    .toString(36)
    .slice(2, 2 + n);
}

export function ingest() {
  const payload = JSON.stringify({
    site_id: SITE_ID,
    user_id: "u_" + randStr(6),
    session_id: "s_" + randStr(10),
    name: "page_view",
    url: "/p/" + (1 + Math.floor(Math.random() * 500)),
    referrer: "/",
    props: { ab: Math.random() < 0.5 ? "A" : "B" },
  });
  const res = http.post(`${BASE_URL}/v1/events`, payload, {
    headers: { "Content-Type": "application/json" },
  });
  check(res, { "202 accepted": (r) => r.status === 202 });
  eventsSent.add(1);
}

export function handleSummary(data) {
  const dir = `results/${VERSION}`;
  const base = `${dir}/ingest`;
  const m = data.metrics.http_req_duration;
  const line = `ingest: p95=${m.values["p(95)"]} p99=${m.values["p(99)"]} avg=${m.values.avg} med=${m.values.med}`;
  return {
    [`${base}.json`]: JSON.stringify(data, null, 2),
    [`${base}.txt`]: line + "\n",
  };
}
