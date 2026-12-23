#!/bin/sh
# Builds each SDK and runs it against test/mock.mjs. PHP and Ruby run in Docker.
cd "$(dirname "$0")" || exit 1
[ $# -gt 0 ] || set -- node python go php ruby rust
PORT=${PORT:-4899}; export PORT; export MOCK=http://127.0.0.1:$PORT
node test/mock.mjs > /dev/null & mock=$!; trap 'kill $mock' EXIT
for _ in 1 2 3 4 5 6 7 8 9 10; do curl -s "$MOCK/_log" > /dev/null && break; sleep 0.5; done
box() { docker run --rm --add-host host.docker.internal:host-gateway -e LANG=C.UTF-8 -e MOCK="http://host.docker.internal:$PORT" -v "$PWD/sdks/$1:/sdk" -v "$PWD/test:/test:ro" -w /sdk "$2" sh -c "$3"; }
failed=0
for l in "$@"; do
  case $l in
    node) (cd sdks/node && npm install --no-package-lock --ignore-scripts --silent && npm run -s build && cd ../.. && node test/node.mjs) ;;
    python) uv run -q --no-cache --isolated --no-project --with ./sdks/python python test/python_test.py ;;
    go) cp test/go_test.go sdks/go/mock_test.go; (cd sdks/go && gofmt -l . | grep -v _test.go; go vet . ./client ./messages && go test -count=1 -run TestAgainstMock .); r=$?; rm sdks/go/mock_test.go; (exit $r) ;;
    php) box php composer:2 'cp -r /sdk /tmp/sdk && cd /tmp/sdk && composer install -q --no-dev --no-interaction && composer require -q --no-interaction guzzlehttp/guzzle && php /test/php_test.php' ;;
    rust) mkdir -p sdks/rust/tests; cp test/rust_test.rs sdks/rust/tests/mock.rs; (cd sdks/rust && CARGO_TARGET_DIR=../../build/cargo cargo test -q --test mock); r=$?; rm -r sdks/rust/tests sdks/rust/Cargo.lock; (exit $r) ;;
    ruby) box ruby ruby:3.4-slim 'gem build -q nexmail.gemspec -o /tmp/n.gem >/dev/null && gem install -q --no-document /tmp/n.gem >/dev/null && ruby /test/ruby_test.rb' ;;
  esac || { echo "$l FAILED"; failed=1; }
done
exit $failed
