# Scenario

```bash
# Make alice follows Bob
curl -i -X POST http://localhost:8082/follow \
  -d '{"follower_id": "alice", "following_id": "bob"}'

# Check who's Alice following
curl -i http://localhost:8082/following/alice

# Post as Bob
curl -i -X POST http://localhost:8081/posts \
  -d '{"user_id": "bob", "content": "Hello, this is my first post!"}'

# See Alice's feed
curl -i http://localhost:8081/feed/alice

```