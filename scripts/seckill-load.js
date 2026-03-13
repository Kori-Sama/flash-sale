import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  scenarios: {
    rush: {
      executor: 'ramping-arrival-rate',
      startRate: 100,
      timeUnit: '1s',
      preAllocatedVUs: 100,
      maxVUs: 5000,
      stages: [
        { target: 1000, duration: '30s' },
        { target: 50000, duration: '60s' },
        { target: 0, duration: '30s' },
      ],
    },
  },
};

const baseURL = __ENV.BASE_URL || 'http://localhost:8080';
const token = __ENV.TOKEN || '';
const seckillItemID = __ENV.SECKILL_ITEM_ID || '7aef1bc0-b996-47ed-98ab-cded4af4c001';

export default function () {
  const response = http.post(
    `${baseURL}/api/v1/seckill/attempts`,
    JSON.stringify({ seckill_item_id: seckillItemID }),
    {
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${token}`,
      },
    },
  );

  check(response, {
    'accepted or rejected': (res) => res.status === 200 || res.status === 202,
  });
  sleep(1);
}

