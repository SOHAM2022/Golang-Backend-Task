#!/bin/bash

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

BASE_URL="http://localhost:3000/api/v1"

echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}Testing User API${NC}"
echo -e "${BLUE}========================================${NC}\n"

# 1. Health Check
echo -e "${GREEN}1. Health Check${NC}"
curl -s http://localhost:3000/health | python3 -m json.tool
echo -e "\n"

# 2. Create User
echo -e "${GREEN}2. Create User (Alice, DOB: 1990-05-10)${NC}"
USER1=$(curl -s -X POST $BASE_URL/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","dob":"1990-05-10"}')
echo $USER1 | python3 -m json.tool
USER1_ID=$(echo $USER1 | python3 -c "import sys, json; print(json.load(sys.stdin)['id'])")
echo -e "\n"

# 3. Create Another User
echo -e "${GREEN}3. Create User (Bob, DOB: 1985-12-25)${NC}"
USER2=$(curl -s -X POST $BASE_URL/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Bob","dob":"1985-12-25"}')
echo $USER2 | python3 -m json.tool
USER2_ID=$(echo $USER2 | python3 -c "import sys, json; print(json.load(sys.stdin)['id'])")
echo -e "\n"

# 4. Get User by ID
echo -e "${GREEN}4. Get User by ID (ID: $USER1_ID)${NC}"
curl -s $BASE_URL/users/$USER1_ID | python3 -m json.tool
echo -e "\n"

# 5. List All Users
echo -e "${GREEN}5. List All Users${NC}"
curl -s "$BASE_URL/users?page=1&page_size=10" | python3 -m json.tool
echo -e "\n"

# 6. Update User
echo -e "${GREEN}6. Update User (ID: $USER1_ID)${NC}"
curl -s -X PUT $BASE_URL/users/$USER1_ID \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice Updated","dob":"1991-03-15"}' | python3 -m json.tool
echo -e "\n"

# 7. Get Updated User
echo -e "${GREEN}7. Get Updated User (verify age changed)${NC}"
curl -s $BASE_URL/users/$USER1_ID | python3 -m json.tool
echo -e "\n"

# 8. Delete User
echo -e "${GREEN}8. Delete User (ID: $USER2_ID)${NC}"
curl -s -X DELETE $BASE_URL/users/$USER2_ID -w "\nHTTP Status: %{http_code}\n"
echo -e "\n"

# 9. Try to Get Deleted User (should fail)
echo -e "${GREEN}9. Try to Get Deleted User (should return 404)${NC}"
curl -s $BASE_URL/users/$USER2_ID | python3 -m json.tool
echo -e "\n"

echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}Testing Complete!${NC}"
echo -e "${BLUE}========================================${NC}"
