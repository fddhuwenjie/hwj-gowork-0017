# API 文档

所有接口返回 JSON。

## POST /api/samples

创建样品并放入架位。

请求体：
```json
{"id":"S1","name":"样品1","position_id":"P1"}
```

响应 201：
```json
{"id":"S1","name":"样品1","current_position_id":"P1"}
```

## POST /api/samples/{id}/move

同冰箱移位。请求体：`{"target_position_id":"P2"}`，响应 200：`{"status":"ok"}`。

## POST /api/samples/{id}/transfer

跨冰箱调拨。请求体：`{"target_position_id":"P9"}`，响应 200：`{"status":"ok"}`。

## POST /api/positions/{id}/lock

锁定架位。请求体：`{"duration_seconds":60}`，响应 200：`{"status":"locked"}`。

## GET /api/positions/available?fridge_id=F1

返回指定冰箱的空闲架位数组。锁定到期会自动视为可用。

## GET /api/positions

返回所有架位。

## GET /api/samples/{id}

返回样品信息。
