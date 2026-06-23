#!/bin/bash

case "$1" in
    up)
    migrate -path migrations -database "postgres://postgres:password@localhost:5432/parking?sslmode=disable" up
    ;;
    down)
    migrate -path migrations -database "postgres://postgres:password@localhost:5432/parking?sslmode=disable" down
    ;;
esac