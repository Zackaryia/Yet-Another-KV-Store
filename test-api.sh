#!/bin/bash
API_URL="http://localhost:8080"
echo "=== Testing Key-Value Store API ==="

echo -e "1. Setting key 'user1' with value 'John Doe'"
curl -X POST $API_URL/kv \
  -H "Content-Type: application/json" \
  -d '{"key": "user1", "value": "John Doe"}'

echo -e "2. Getting key 'user1'"
curl $API_URL/kv/user1

echo -e "3. Updating key 'user1' with value 'Jane Doe'"
curl -X POST $API_URL/kv \
  -H "Content-Type: application/json" \
  -d '{"key": "user1", "value": "Jane Doe"}'

echo -e "4. Getting updated key 'user1'"
curl $API_URL/kv/user1

echo -e "5. Setting key 'user2' with value 'Bob Smith'"
curl -X POST $API_URL/kv \
  -H "Content-Type: application/json" \
  -d '{"key": "user2", "value": "Bob Smith"}'

echo -e "6. Getting non-existent key 'user3'"
curl $API_URL/kv/user3

echo -e "7. Deleting key 'user1'"
curl -X DELETE $API_URL/kv/user1

echo -e "8. Getting deleted key 'user1'"
curl $API_URL/kv/user1

echo -e "9. Deleting non-existent key 'user3'"
curl -X DELETE $API_URL/kv/user3

echo -e "10. Health check"
curl $API_URL/health

echo -e "=== Testing Complete ==="
