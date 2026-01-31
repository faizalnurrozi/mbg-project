import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
    stages: [
        { duration: '30s', target: 10 }, // Ramp up to 10 users (writes are heavier)
        { duration: '1m', target: 10 },
        { duration: '30s', target: 0 },
    ],
    thresholds: {
        http_req_duration: ['p(95)<800'], // Writes involve DB tx + external service calls
    },
};

const BASE_URL = __ENV.BASE_URL || 'http://host.docker.internal:8080/api/v1';

// Seed data IDs (Update these based on your seeded database)
const SUPPLIER_ID = 'SUP-001';
const BRANCH_ID = 'BRANCH-001';
const ITEM_ID = 'ITEM-001';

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
    const payload = JSON.stringify({
        supplier_id: SUPPLIER_ID,
        branch_id: BRANCH_ID,
        order_date: new Date().toISOString(),
        items: [
            {
                item_id: ITEM_ID,
                quantity: 5,
                unit_price: 15000
            }
        ]
    });

    const params = {
        headers: {
            'Authorization': `Bearer ${data.token}`,
            'Content-Type': 'application/json',
        },
    };

    const res = http.post(`${BASE_URL}/source/procurement-orders`, payload, params);

    check(res, {
        'is status 201': (r) => r.status === 201,
        'has order id': (r) => r.json('data.id') !== undefined,
    });

    sleep(2); // Think time between orders
}
