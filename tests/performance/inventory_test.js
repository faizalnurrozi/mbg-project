import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
    stages: [
        { duration: '30s', target: 50 }, // Ramp up to 50 users (high read)
        { duration: '1m', target: 50 },
        { duration: '30s', target: 0 },
    ],
    thresholds: {
        http_req_duration: ['p(95)<200'], // Read operations should be fast (<200ms)
    },
};

const BASE_URL = __ENV.BASE_URL || 'http://host.docker.internal:8080/api/v1';

// Setup: Login to get token
export function setup() {
    const payload = JSON.stringify({
        username: 'admin',
        password: 'password123',
    });
    const headers = { 'Content-Type': 'application/json' };
    const res = http.post(`${BASE_URL}/users/login`, payload, { headers });

    if (res.status !== 200) {
        throw new Error(`Login failed: ${res.status} ${res.body}`);
    }

    return { token: res.json('data.access_token') };
}

export default function (data) {
    const params = {
        headers: {
            'Authorization': `Bearer ${data.token}`,
            'Content-Type': 'application/json',
        },
    };

    const res = http.get(`${BASE_URL}/inventory/items?page=1&limit=10`, params);

    check(res, {
        'is status 200': (r) => r.status === 200,
        'has items': (r) => r.json('data') !== undefined,
    });

    sleep(0.5); // Short sleep for frequent reads
}
