#!/bin/sh
# Tests for wfar. Needs python3 for the fake ntfy server (test/fake_ntfy.py).
set -u

root=$(cd "$(dirname "$0")/.." && pwd)
wfar=$root/wfar
tmp=$(mktemp -d)
srv=

cleanup() {
  if [ -n "$srv" ]; then kill "$srv" 2>/dev/null; fi
  rm -rf "$tmp"
}
trap cleanup EXIT
trap 'exit 1' INT TERM

python3 -I "$root/test/fake_ntfy.py" "$tmp/port" >"$tmp/requests" &
srv=$!
tries=0
until [ -s "$tmp/port" ]; do
  tries=$((tries + 1))
  [ "$tries" -le 50 ] || { echo "fake ntfy server did not start" >&2; exit 1; }
  sleep 0.1
done
NTFY_SERVER=http://127.0.0.1:$(cat "$tmp/port")
export NTFY_SERVER
unset NTFY_TOKEN NTFY_TITLE NTFY_PRIORITY NTFY_MESSAGE

failures=0
check() { # description expected actual
  if [ "$2" = "$3" ]; then
    printf 'ok    %s\n' "$1"
  else
    printf 'FAIL  %s\n      expected: %s\n      actual:   %s\n' "$1" "$2" "$3"
    failures=$((failures + 1))
  fi
}

# Start a 1-second process that is not our child (as wfar normally sees it) and print its PID.
target() { sh -c 'sleep 1 >/dev/null 2>&1 & echo $!'; }
gone() { if ps -p "$1" >/dev/null 2>&1; then echo no; else echo yes; fi; }
last_request() { tail -n 1 "$tmp/requests"; }
request_count() { wc -l <"$tmp/requests" | tr -d ' '; }

# A PATH holding only what wfar needs, with a fake uname, so each wait strategy runs on any OS.
mkbin() { # dir uname-output
  mkdir -p "$1"
  for tool in ps curl sleep cat; do ln -s "$(command -v "$tool")" "$1/$tool"; done
  printf '#!/bin/sh\necho %s\n' "$2" >"$1/uname"
  chmod +x "$1/uname"
}
# A stand-in for waitpid or caffeinate: records its arguments, then waits by polling.
mkwaiter() { # path
  cat >"$1" <<'EOF'
#!/bin/sh
echo "$*" >"$0.called"
for arg; do pid=$arg; done
while ps -p "$pid" >/dev/null 2>&1; do sleep 1; done
EOF
  chmod +x "$1"
}

echo "# usage"
out=$("$wfar" --help); status=$?
check "--help exits 0" 0 "$status"
check "--help prints usage" "usage: wfar PID TOPIC [command [args...]]" "$(echo "$out" | head -n 1)"
"$wfar" >/dev/null 2>&1; check "no arguments exits 2" 2 $?
"$wfar" 1 >/dev/null 2>&1; check "missing topic exits 2" 2 $?

echo "# unknown process"
before=$(request_count)
err=$("$wfar" 4194304 builds 2>&1); status=$?
check "exits 1" 1 "$status"
check "says so" "wfar: no process 4194304" "$err"
check "sends nothing" "$before" "$(request_count)"

echo "# notification"
pid=$(target); start=$(date +%s)
"$wfar" "$pid" builds; status=$?
check "exits 0" 0 "$status"
check "returns only after the process exits" yes "$(gone "$pid")"
check "returns within 3s of a 1s process" yes "$([ $(($(date +%s) - start)) -le 3 ] && echo yes || echo no)"
check "default notification" "/builds|-|3|-|Process $pid exited" "$(last_request)"

pid=$(target)
NTFY_TITLE="Build done" NTFY_PRIORITY=5 NTFY_TOKEN=tk_secret NTFY_MESSAGE="All good" "$wfar" "$pid" builds
check "title, priority, token and message from env" "/builds|Build done|5|Bearer tk_secret|All good" "$(last_request)"

echo "# follow-up command"
pid=$(target); before=$(request_count)
OUT=$tmp/out REQUESTS=$tmp/requests "$wfar" "$pid" builds \
  sh -c 'printf "%s|" "$@" >"$OUT"; wc -l <"$REQUESTS" | tr -d " " >"$OUT.count"' _ "a b" c
check "gets its arguments intact" "a b|c|" "$(cat "$tmp/out")"
check "runs after the notification is sent" "$((before + 1))" "$(cat "$tmp/out.count")"

pid=$(target)
"$wfar" "$pid" builds sh -c 'exit 7'; check "its exit status becomes wfar's" 7 $?

echo "# failed notification"
pid=$(target)
out=$("$wfar" "$pid" fail echo ran 2>"$tmp/err"); status=$?
check "follow-up still runs" ran "$out"
check "exit status is the follow-up's" 0 "$status"
check "warns" yes "$(grep -q 'wfar: notification failed' "$tmp/err" && echo yes || echo no)"

pid=$(target)
"$wfar" "$pid" fail 2>/dev/null; check "without a follow-up, exits 0" 0 $?

echo "# wait strategies"
bin=$tmp/bin-waitpid; mkbin "$bin" Linux; mkwaiter "$bin/waitpid"
pid=$(target); PATH=$bin "$wfar" "$pid" builds
check "Linux with waitpid: calls waitpid PID" "$pid" "$(cat "$bin/waitpid.called" 2>/dev/null)"
check "Linux with waitpid: notifies after exit" "/builds|-|3|-|Process $pid exited" "$(last_request)"

bin=$tmp/bin-darwin; mkbin "$bin" Darwin; mkwaiter "$bin/caffeinate"
pid=$(target); PATH=$bin "$wfar" "$pid" builds
check "macOS: calls caffeinate -w PID" "-w $pid" "$(cat "$bin/caffeinate.called" 2>/dev/null)"
check "macOS: notifies after exit" "/builds|-|3|-|Process $pid exited" "$(last_request)"

bin=$tmp/bin-poll; mkbin "$bin" Linux
pid=$(target); PATH=$bin "$wfar" "$pid" builds
check "no waitpid: polls until the process exits" yes "$(gone "$pid")"
check "no waitpid: notifies after exit" "/builds|-|3|-|Process $pid exited" "$(last_request)"

echo
if [ "$failures" -eq 0 ]; then
  echo "all tests passed"
else
  echo "$failures test(s) failed"
  exit 1
fi
