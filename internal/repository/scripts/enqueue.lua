-- KEYS[1]=queue:pending KEYS[2]=idem:{key} or empty string
-- ARGV: 1=id 2=type 3=name 4=payload 5=max_attempts
local t = redis.call('TIME')
local now = tonumber(t[1])
if KEYS[2] ~= '' then
  local ok = redis.call('SET', KEYS[2], ARGV[1], 'NX', 'EX', 86400)
  if not ok then
    return {0, redis.call('GET', KEYS[2])}
  end
end
redis.call('HSET', 'jobs:' .. ARGV[1],
  'id', ARGV[1], 'type', ARGV[2], 'name', ARGV[3], 'payload', ARGV[4],
  'status', 'pending', 'attempts', 0, 'max_attempts', ARGV[5],
  'last_error', '', 'created_at', now, 'updated_at', now)
redis.call('LPUSH', KEYS[1], ARGV[1])
return {1, ARGV[1]}