// Example k6 performance test for Zamski Vibe Guard
// This tests a public API and generates metrics that can be verified against goals

import http from 'k6/http';
import { sleep, check } from 'k6';

export const options = {
  vus: 10,           // 10 virtual users
  duration: '10s',   // Run for 10 seconds (quick demo)
  thresholds: {
    http_req_duration: ['p(95)<1000'], // 95% of requests should be below 1000ms
  },
};

export default function () {
  // Test a public API endpoint
  const res = http.get('https://test-api.k6.io/public/crocodiles/');

  // Check if response is successful
  check(res, {
    'status is 200': (r) => r.status === 200,
    'response time < 1000ms': (r) => r.timings.duration < 1000,
  });

  sleep(1);
}
