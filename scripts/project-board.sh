#!/usr/bin/env bash
# scripts/project-board.sh
# Helper CLI for autonomous agents to inspect GitHub Project #8 with reliable pagination.

set -euo pipefail

STATUS="${1:-}"

if [ -n "$STATUS" ]; then
  gh project item-list 8 --owner @me --limit 100 --format json | jq --arg s "$STATUS" '.items[] | select(.status == $s) | {id: .id, status: .status, number: .content.number, title: .content.title, url: .content.url}'
else
  gh project item-list 8 --owner @me --limit 100 --format json | jq '.items[] | {id: .id, status: .status, number: .content.number, title: .content.title, url: .content.url}'
fi
