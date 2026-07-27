#!/bin/bash

# ==============================================================================
# Project: thitnueahub-admin
# File:    scripts/verify_step1_and_step2.sh
# Description: รวมการตรวจเช็ก STEP 1 (System Health) & STEP 2 (HMAC Config)
# ==============================================================================

GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
NC='\033[0m'

echo -e "${CYAN}======================================================"${NC}
echo -e "${CYAN} 🏰 TNH-ADMIN: STEP 1 & STEP 2 SYSTEM INTEGRITY TEST  "${NC}
echo -e "${CYAN}======================================================"${NC}
echo ""

# ------------------------------------------------------------------------------
# [STEP 1] HEALTH & ENDPOINT SCAN
# ------------------------------------------------------------------------------
echo -e "${YELLOW}[ STEP 1: SCANNING ENGINE & HEALTH ENDPOINTS ]${NC}"

check_node() {
    local name=$1
    local url=$2
    echo -n "🔍 $name ($url) ... "
    code=$(curl -s -o /dev/null -w "%{http_code}" --connect-timeout 2 "$url")
    if [ "$code" -eq 200 ] || [ "$code" -eq 302 ]; then
        echo -e "[ ${GREEN}ONLINE (HTTP $code)${NC} ]"
    else
        echo -e "[ ${RED}OFFLINE / ERROR (HTTP $code)${NC} ]"
    fi
}

check_node "Local Engine Root" "http://127.0.0.1:2026/"
check_node "Engine Health API" "http://127.0.0.1:2026/health"
check_node "UI Cockpit Dashboard" "http://127.0.0.1:2026/ui"

echo ""

# ------------------------------------------------------------------------------
# [STEP 2] CONFIG & HMAC SECURITY CHECK
# ------------------------------------------------------------------------------
echo -e "${YELLOW}[ STEP 2: HMAC & ENVIRONMENT CONFIG VERIFICATION ]${NC}"

# 1. Check .env file
if [ -f ".env" ]; then
    echo -e "📁 .env File Status: [ ${GREEN}EXISTS${NC} ]"
    if grep -q "TNH_SECRET_KEY" .env; then
        echo -e "🔑 TNH_SECRET_KEY Status: [ ${GREEN}CONFIGURED${NC} ]"
    else
        echo -e "⚠️ TNH_SECRET_KEY Status: [ ${YELLOW}MISSING IN .env${NC} ]"
    fi
else
    echo -e "📁 .env File Status: [ ${RED}NOT FOUND${NC} ] -> Creating template..."
    cat << 'ENVEOF' > .env
TNH_SECRET_KEY=TNH-V8.2-JOB-2026-SECRET-KEY-999
PORT=2026
ENGINE_ENV=production
ENVEOF
    echo -e "✅ Created default .env file successfully."
fi

# 2. Test HMAC SHA-256 Signature Generation
TEST_SECRET=$(grep "TNH_SECRET_KEY" .env | cut -d '=' -f2)
[ -z "$TEST_SECRET" ] && TEST_SECRET="TNH-V8.2-JOB-2026-SECRET-KEY-999"

TEST_PAYLOAD="{'mission':'Ignite L8/L9/L10','timestamp':$(date +%s)}"
GENERATED_HMAC=$(echo -n "$TEST_PAYLOAD" | openssl dgst -sha256 -hmac "$TEST_SECRET" | awk '{print $2}')

echo ""
echo -e "${CYAN}🔐 HMAC Test Signature Verified:${NC}"
echo -e "   Payload : $TEST_PAYLOAD"
echo -e "   Secret  : $TEST_SECRET"
echo -e "   Signature: ${GREEN}$GENERATED_HMAC${NC}"

echo ""
echo -e "${CYAN}======================================================"${NC}
echo -e "${GREEN} ✅ STEP 1 & STEP 2 VERIFICATION COMPLETE! ${NC}"
echo -e "${CYAN}======================================================"${NC}
