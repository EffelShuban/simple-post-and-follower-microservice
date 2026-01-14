# Scenario

```bash
# Make alice follows Bob
curl -i -X POST http://localhost:8082/follow \
  -H "Content-Type: application/json" \
  -d '{"follower_id": "alice", "following_id": "bob"}'

# Check who's Alice following
curl -i http://localhost:8082/following/alice

# Post as Bob
curl -i -X POST http://localhost:8081/posts \
  -H "Content-Type: application/json" \
  -d '{"user_id": "bob", "content": "Hello, this is my first post!", "created_at": ""}'

# See Alice's feed
curl -i http://localhost:8081/feed/alice

# Post to test deletion
curl -X POST http://localhost:8080/posts \
     -H "Content-Type: application/json" \
     -d '{
           "user_id": "tester",
           "content": "This post is from the past!",
           "created_at": "2023-11-15T10:00:00Z"
         }'

```

## docker

```bash
docker compose up --build --d

docker compose down

sudo docker-compose logs -f post-service
```