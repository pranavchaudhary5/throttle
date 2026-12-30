-- Token bucket, run inside Redis so that refill, check and spend happen as one
-- step.
--
-- KEYS[1] = bucket key
-- ARGV    = capacity, refill rate (tokens per second), cost
-- Returns {allowed (1 or 0), tokens left, seconds to wait}; the last two are
-- strings, because Redis would cut off the decimals of a number.
local key = KEYS[1]
local capacity = tonumber(ARGV[1])
local rate = tonumber(ARGV[2])
local cost = tonumber(ARGV[3])

-- use Redis's clock, so all app copies agree
local t = redis.call('TIME')
local now = tonumber(t[1]) + tonumber(t[2]) / 1000000

-- load the bucket, or start with a full one
local data = redis.call('HMGET', key, 'tokens', 'last')
local tokens = tonumber(data[1]) or capacity
local last = tonumber(data[2]) or now

-- lazy refill
tokens = math.min(capacity, tokens + math.max(0, now - last) * rate)

-- check and spend
local allowed = 0
local retry = 0
if tokens >= cost then
  allowed = 1
  tokens = tokens - cost
else
  retry = (cost - tokens) / rate
end

-- save, and delete the key once the bucket would be full again
redis.call('HSET', key, 'tokens', tostring(tokens), 'last', string.format('%.6f', now))
redis.call('PEXPIRE', key, math.ceil(capacity / rate * 1000))

return {allowed, tostring(tokens), tostring(retry)}