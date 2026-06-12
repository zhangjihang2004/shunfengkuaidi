#!/bin/sh
set -e

# 用环境变量替换配置模板中的占位符
envsubst < etc/courier.yaml > etc/courier-resolved.yaml

exec ./rpc -f etc/courier-resolved.yaml
