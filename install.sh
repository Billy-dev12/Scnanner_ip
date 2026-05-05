#!/bin/bash

# Perangkat Scanner CLI Installer
# Author: Billy-dev12

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}==========================================${NC}"
echo -e "${BLUE}   🔍 Perangkat Scanner CLI Installer    ${NC}"
echo -e "${BLUE}==========================================${NC}"

# Check for dependencies
check_dep() {
    if ! command -v $1 &> /dev/null; then
        echo -e "${YELLOW}⚠️  $1 tidak ditemukan.${NC}"
        return 1
    else
        echo -e "${GREEN}✅ $1 sudah terpasang.${NC}"
        return 0
    fi
}

echo -e "\n📋 Mengecek dependensi..."
check_dep "bettercap" || echo -e "${RED}Silakan instal bettercap: sudo apt install bettercap${NC}"
check_dep "nmap" || echo -e "${RED}Silakan instal nmap: sudo apt install nmap${NC}"

# Detect OS and Arch
OS="$(uname -s)"
ARCH="$(uname -m)"

if [ "$OS" != "Linux" ]; then
    echo -e "${RED}❌ Maaf, saat ini hanya mendukung Linux.${NC}"
    exit 1
fi

# Define URLs (Replace with your actual GitHub Release URL later)
# For now, we point to the main branch binary if available, but Releases is better
REPO="Billy-dev12/Scnanner_ip"
BINARY_URL="https://raw.githubusercontent.com/$REPO/main/app_build/ScannerIp"

echo -e "\n📥 Mendownload binary dari GitHub..."
curl -L $BINARY_URL -o scanner_ip

if [ ! -f scanner_ip ]; then
    echo -e "${RED}❌ Gagal mendownload binary.${NC}"
    exit 1
fi

chmod +x scanner_ip

echo -e "\n⚙️  Memindahkan binary ke /usr/local/bin (memerlukan sudo)..."
sudo mv scanner_ip /usr/local/bin/scanner_ip

echo -e "\n${GREEN}==========================================${NC}"
echo -e "${GREEN}🎉 Instalasi Selesai!${NC}"
echo -e "${GREEN}Ketik 'sudo scanner_ip' untuk memulai.${NC}"
echo -e "${GREEN}==========================================${NC}"
