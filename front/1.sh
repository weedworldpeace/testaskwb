#!/bin/sh
sed -i "s/%%BACKEND_PORT%%/${BACKEND_PORT}/" ./../static/index.html
exec "$@"