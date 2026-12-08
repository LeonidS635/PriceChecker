-- KEYS: metadata, results, result index.
-- ARGV: absolute expiration in milliseconds, then metadata field/value pairs.
-- Refuse to reinitialize an existing search: MAXLEN 0 would erase its results.
if redis.call('EXISTS', KEYS[1], KEYS[2], KEYS[3]) ~= 0 then
    return redis.error_reply('search already exists')
end

redis.call('HSET', KEYS[1], unpack(ARGV, 2))
redis.call('PEXPIREAT', KEYS[1], ARGV[1])

-- Create an empty stream in one command. The placeholder is trimmed before
-- readers can observe it; subsequent result appends do not use MAXLEN.
redis.call('XADD', KEYS[2], 'MAXLEN', '=', 0, '*', '_', '_')
redis.call('PEXPIREAT', KEYS[2], ARGV[1])

-- Keep a reserved field so the hash exists before the first task result.
redis.call('HSET', KEYS[3], '_init', '1')
redis.call('PEXPIREAT', KEYS[3], ARGV[1])

return 1
