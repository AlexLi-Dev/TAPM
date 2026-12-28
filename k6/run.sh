# 默认压测
k6 run k6/order_add.js

# 指定 BASE_URL
k6 run -e BASE_URL=http://127.0.0.1:8081 k6/order_add.js

# 输出到 InfluxDB/Prometheus（可选）
k6 run --out json=result.json k6/order_add.js