#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
[ -f backend/.env ] || cp backend/.env.example backend/.env
[ -f frontend/.env ] || cp frontend/.env.example frontend/.env
[ -f admin/.env ] || cp admin/.env.example admin/.env
echo "Starting HireFlow on Backend :5104, Frontend :3104, Admin :4104..."
npm start
