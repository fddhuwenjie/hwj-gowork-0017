# curl 示例

```bash
# 创建样品并放入 P1
curl -X POST http://localhost:8080/api/samples \
  -H 'Content-Type: application/json' \
  -d '{"id":"S1","name":"样品1","position_id":"P1"}'

# 同冰箱移位到 P2
curl -X POST http://localhost:8080/api/samples/S1/move \
  -H 'Content-Type: application/json' \
  -d '{"target_position_id":"P2"}'

# 跨冰箱调拨到 P9
curl -X POST http://localhost:8080/api/samples/S1/transfer \
  -H 'Content-Type: application/json' \
  -d '{"target_position_id":"P9"}'

# 锁定架位 P2 60 秒
curl -X POST http://localhost:8080/api/positions/P2/lock \
  -H 'Content-Type: application/json' \
  -d '{"duration_seconds":60}'

# 查询 F1 空闲架位
curl 'http://localhost:8080/api/positions/available?fridge_id=F1'
```
