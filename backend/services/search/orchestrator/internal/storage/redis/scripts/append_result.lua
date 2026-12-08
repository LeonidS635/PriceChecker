-- KEYS: results, result index.
-- ARGV: deduplication key, opaque payload.
-- Never recreate a missing index without its original expiration.
if redis.call('EXISTS', KEYS[2]) == 0 then
    return false
end

local existing = redis.call('HGET', KEYS[2], ARGV[1])
if existing then
    return existing
end

local cursor = redis.call('XADD', KEYS[1], 'NOMKSTREAM', '*', 'payload', ARGV[2])
if not cursor then
    return false
end

redis.call('HSET', KEYS[2], ARGV[1], cursor)

return cursor
