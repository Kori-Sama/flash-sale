package redisx

import (
	"context"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

const AcquireAttemptScript = `
local stockKey = KEYS[1]
local userKey = KEYS[2]
local attemptKey = KEYS[3]

local nowMs = tonumber(ARGV[1])
local startMs = tonumber(ARGV[2])
local endMs = tonumber(ARGV[3])
local attemptId = ARGV[4]
local userId = ARGV[5]
local productId = ARGV[6]
local itemId = ARGV[7]
local amountCents = ARGV[8]
local ttlSeconds = tonumber(ARGV[9])

if nowMs < startMs then
  return {0, 'NOT_STARTED'}
end

if nowMs > endMs then
  return {0, 'ENDED'}
end

if redis.call('EXISTS', userKey) == 1 then
  return {0, 'DUPLICATE'}
end

local stock = tonumber(redis.call('GET', stockKey) or '-1')
if stock <= 0 then
  return {0, 'SOLD_OUT'}
end

redis.call('DECR', stockKey)
redis.call('SET', userKey, attemptId, 'EX', ttlSeconds)
redis.call('HSET', attemptKey,
  'attempt_id', attemptId,
  'status', 'QUEUED',
  'user_id', userId,
  'product_id', productId,
  'seckill_item_id', itemId,
  'amount_cents', amountCents,
  'updated_at', tostring(nowMs)
)
redis.call('EXPIRE', attemptKey, ttlSeconds)
return {1, 'QUEUED'}
`

func StockKey(itemID string) string {
	return "stock:item:" + itemID
}

func UserLockKey(itemID, userID string) string {
	return "stock:user:" + itemID + ":" + userID
}

func AttemptKey(attemptID string) string {
	return "attempt:" + attemptID
}

func WarmStock(ctx context.Context, client *redis.Client, itemID string, stock int) error {
	return client.SetNX(ctx, StockKey(itemID), stock, 0).Err()
}

func SetAttemptStatus(ctx context.Context, client *redis.Client, attemptID, status string, extra map[string]string, ttl time.Duration) error {
	fields := map[string]any{"status": status, "updated_at": strconv.FormatInt(time.Now().UnixMilli(), 10)}
	for key, value := range extra {
		fields[key] = value
	}
	if err := client.HSet(ctx, AttemptKey(attemptID), fields).Err(); err != nil {
		return err
	}
	return client.Expire(ctx, AttemptKey(attemptID), ttl).Err()
}

func ReleaseStock(ctx context.Context, client *redis.Client, itemID, userID string) error {
	pipe := client.TxPipeline()
	pipe.Incr(ctx, StockKey(itemID))
	pipe.Del(ctx, UserLockKey(itemID, userID))
	_, err := pipe.Exec(ctx)
	return err
}
