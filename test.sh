curl "http://127.0.0.1:8081/order/add?uid=1&skuid=1&num=1"


curl "http://127.0.0.1:8081/order/add?uid=2&skuid=2&num=1"
curl "http://127.0.0.1:8081/order/add?uid=2&skuid=2&num=1"


cloc . --include-lang=Go

cloc . --exclude-dir=.idea

cloc .