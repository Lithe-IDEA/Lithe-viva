#!/bin/sh
# Acceptance script for the experimental C ABI (issue #107).
#
# Builds the C client once and runs the same shared library against both host
# backends: purego (default) and cgo (-tags capi_cgo). The client's sha256 is
# compared before and after each run, so a passing run also says the two
# backends were handed the same binary.
#
#   sh capi/test.sh            # both backends
#   sh capi/test.sh purego     # one backend
#   sh capi/test.sh cgo
set -eu

cd "$(dirname "$0")/.."
root=$(pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

which=${1:-both}
case "$which" in both|purego|cgo) ;; *) exit 2 ;; esac
set --
# Windows-native Go and gcc cannot read MSYS's /tmp paths; cygpath -m gives the
# C:/... form both of them accept.
native_path() {
	if command -v cygpath >/dev/null 2>&1; then
		cygpath -m "$1"
	else
		printf '%s\n' "$1"
	fi
}
cc=${CC:-}
case "$(uname -s)" in
Darwin)
	[ -n "$cc" ] || cc=cc
	lib="$work/libviva_client.dylib"
	interact_lib="$work/libviva_interact.dylib"
	scroll_lib="$work/libviva_scroll.dylib"
	list_lib="$work/libviva_list.dylib"
	tree_lib="$work/libviva_tree.dylib"
	set -- -dynamiclib "$@"
	;;
MINGW*|MSYS*|CYGWIN*)
	[ -n "$cc" ] || cc=gcc
	lib="$work/libviva_client.dll"
	interact_lib="$work/libviva_interact.dll"
	scroll_lib="$work/libviva_scroll.dll"
	list_lib="$work/libviva_list.dll"
	tree_lib="$work/libviva_tree.dll"
	set -- -shared "$@"
	;;
*)
	[ -n "$cc" ] || cc=cc
	lib="$work/libviva_client.so"
	interact_lib="$work/libviva_interact.so"
	scroll_lib="$work/libviva_scroll.so"
	list_lib="$work/libviva_list.so"
	tree_lib="$work/libviva_tree.so"
	set -- -shared -fPIC "$@"
	;;
esac
"$cc" -O2 -Wall -Wextra -Werror -std=c11 -I "$(native_path "$root/capi")" "$(native_path "$root/capi/testdata/viva_client.c")" "$@" -o "$(native_path "$lib")"
"$cc" -O2 -Wall -Wextra -Werror -std=c11 -I "$(native_path "$root/capi")" "$(native_path "$root/capi/testdata/viva_interact_client.c")" "$@" -o "$(native_path "$interact_lib")"
"$cc" -O2 -Wall -Wextra -Werror -std=c11 -I "$(native_path "$root/capi")" "$(native_path "$root/capi/testdata/viva_scroll_client.c")" "$@" -o "$(native_path "$scroll_lib")"
"$cc" -O2 -Wall -Wextra -Werror -std=c11 -I "$(native_path "$root/capi")" "$(native_path "$root/capi/testdata/viva_list_client.c")" "$@" -o "$(native_path "$list_lib")"
"$cc" -O2 -Wall -Wextra -Werror -std=c11 -I "$(native_path "$root/capi")" "$(native_path "$root/capi/testdata/viva_tree_client.c")" "$@" -o "$(native_path "$tree_lib")"
echo "client: $lib"
echo "interact client: $interact_lib"
echo "scroll client: $scroll_lib"
echo "list client: $list_lib"
echo "tree client: $tree_lib"
sha256() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1" | cut -d' ' -f1
	else
		shasum -a 256 "$1" | cut -d' ' -f1
	fi
}
echo "sha256: $(sha256 "$lib")"

digest=$(sha256 "$lib")
interact_digest=$(sha256 "$interact_lib")
scroll_digest=$(sha256 "$scroll_lib")
list_digest=$(sha256 "$list_lib")
tree_digest=$(sha256 "$tree_lib")
status=0

echo "--- generated files ---"
go run ./capi/cmd/capigen -root . -check || status=1

run() {
	expect=$1
	name=$2
	shift 2
	echo "--- $name ---"
	VIVA_CAPI_EXPECT_BACKEND="$expect" VIVA_CAPI_CLIENT_LIB="$(native_path "$lib")" VIVA_CAPI_INTERACT_LIB="$(native_path "$interact_lib")" VIVA_CAPI_SCROLL_LIB="$(native_path "$scroll_lib")" VIVA_CAPI_LIST_LIB="$(native_path "$list_lib")" VIVA_CAPI_TREE_LIB="$(native_path "$tree_lib")" go test -timeout 90s -count=1 "$@" ./capi/ || status=1
	test "$(sha256 "$lib")" = "$digest" || exit 1
	test "$(sha256 "$interact_lib")" = "$interact_digest" || exit 1
	test "$(sha256 "$scroll_lib")" = "$scroll_digest" || exit 1
	test "$(sha256 "$list_lib")" = "$list_digest" || exit 1
	test "$(sha256 "$tree_lib")" = "$tree_digest" || exit 1
}

if [ "$which" = both ] || [ "$which" = purego ]; then
	run purego "purego (default, one process-level callback)" -v
fi
if [ "$which" = both ] || [ "$which" = cgo ]; then
	run cgo "cgo (-tags capi_cgo, one exported trampoline)" -tags capi_cgo -v
fi

exit $status
