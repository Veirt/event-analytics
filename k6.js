import { check } from "k6";
import http from "k6/http";

export const options = {
  vus: 50,
  duration: "60s",
  thresholds: {
    http_req_duration: ["p(95)<50"],
    http_req_failed: ["rate<0.01"],
  },
};

function randStr(n) {
  return Math.random()
    .toString(36)
    .slice(2, 2 + n);
}

export default function () {
  const payload = JSON.stringify({
    site_id: "siteA",
    user_id: "u_" + randStr(6),
    session_id: "s_" + randStr(8),
    name: "page_view",
    url: "/p/" + (1 + Math.floor(Math.random() * 500)),
    referrer: "/",
    props: { ab: Math.random() < 0.5 ? "A" : "B" },
  });

  const params = {
    headers: {
      "Content-Type": "application/json",
    },
  };

  const res = http.post("http://localhost:3000/v1/events", payload, params);
  check(res, { "status is 202": (r) => r.status === 202 });
}
