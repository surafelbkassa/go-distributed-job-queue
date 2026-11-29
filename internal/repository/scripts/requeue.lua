-- KEYS[1]=queue:dead KEYS[2]=queue:pending
-- ARGV[1]=id
if redis.call('LREM', KEYS[1], 1, ARGV[1]) == 0 then return 0 end
redis.call('HSET', 'jobs:' .. ARGV[1], 'status', 'pending', 'attempts', 0, 'last_error', '')
redis.call('LPUSH', KEYS[2], ARGV[1])
return 1