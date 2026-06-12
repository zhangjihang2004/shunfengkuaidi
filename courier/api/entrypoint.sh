#!/bin/sh
set -e

# 用环境变量替换配置模板中的占位符
envsubst < etc/courier-api.yaml > etc/courier-api-resolved.yaml

exec ./api -f etc/courier-api-resolved.yaml
