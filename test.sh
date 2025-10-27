#!/bin/bash

# Simple test script for the weather service
# Usage: ./test.sh

API_URL="http://localhost:8080"

echo "Testing Weather Service..."
echo "=========================="
echo ""

# Test 1: Health check
echo "Test 1: Health Check"
echo "--------------------"
curl -s "$API_URL/health"
echo -e "\n"
echo ""

# Test 2: Valid CEP
echo "Test 2: Valid CEP (01310100 - São Paulo)"
echo "-----------------------------------------"
curl -s "$API_URL/weather?cep=01310100"
echo -e "\n"
echo ""

# Test 3: Invalid CEP format (too short)
echo "Test 3: Invalid CEP Format (too short)"
echo "---------------------------------------"
curl -s "$API_URL/weather?cep=01310"
echo -e "\n"
echo ""

# Test 4: Invalid CEP format (too long)
echo "Test 4: Invalid CEP Format (too long)"
echo "--------------------------------------"
curl -s "$API_URL/weather?cep=013101000"
echo -e "\n"
echo ""

# Test 5: CEP not found
echo "Test 5: CEP Not Found"
echo "---------------------"
curl -s "$API_URL/weather?cep=00000000"
echo -e "\n"
echo ""

# Test 6: Missing CEP
echo "Test 6: Missing CEP parameter"
echo "-----------------------------"
curl -s "$API_URL/weather"
echo -e "\n"
echo ""

echo "Tests completed!"

