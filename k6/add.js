import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate, Trend } from 'k6/metrics';

// 自定义指标
const errorRate = new Rate('order_errors');
const orderDuration = new Trend('order_duration', true);

// 压测配置
export const options = {
    stages: [
        { duration: '10s', target: 10 },   // 10 秒内升到 10 并发
        { duration: '30s', target: 10 },   // 保持 10 并发 30 秒
        { duration: '10s', target: 30 },   // 10 秒内升到 30 并发
        { duration: '30s', target: 30 },   // 保持 30 并发 30 秒
        { duration: '10s', target: 0 },    // 10 秒内降到 0
    ],
    thresholds: {
        http_req_duration: ['p(95)<500', 'p(99)<1000'], // 95% 请求 < 500ms，99% < 1s
        order_errors: ['rate<0.01'],                     // 错误率 < 1%
    },
};

const BASE_URL = __ENV.BASE_URL || 'http://127.0.0.1:8081';

export default function () {
    // 随机 uid/skuid，避免固定值导致缓存或库存集中
    const uid = Math.floor(Math.random() * 3) + 1;     // 1~3
    const skuid = Math.floor(Math.random() * 3) + 1;   // 1~3
    const num = 1;

    const url = `${BASE_URL}/order/add?uid=${uid}&skuid=${skuid}&num=${num}`;

    const start = Date.now();
    const res = http.get(url, {
        tags: { name: 'order_add' },
        timeout: '5s',
    });
    orderDuration.add(Date.now() - start);

    // 校验响应
    const ok = check(res, {
        'status is 200': (r) => r.status === 200,
        'body code is 200': (r) => {
            try {
                return r.json('code') === 200;
            } catch (e) {
                return false;
            }
        },
    });

    errorRate.add(!ok);

    sleep(0.1); // 每个虚拟用户每次迭代间隔 100ms
}