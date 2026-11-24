#!/usr/bin/env bash
# Print the public API of the waroom-client-go version pinned in go.mod, and how waroomctl uses it.
# go.work may point to ../waroom-client-go (a local checkout), so use GOWORK=off to read the pinned version.
set -euo pipefail

repo_root=$(git rev-parse --show-toplevel)
cd "$repo_root"

mod=github.com/topotal/waroom-client-go
version=$(GOWORK=off go list -m -f '{{.Version}}' "$mod")
dir=$(GOWORK=off go mod download -json "$mod@$version" | jq -r .Dir)
client_go=$(ls "$dir"/waroom/*.go | grep -v '_test\.go$')
cmd_go=$(ls cmd/*.go | grep -v '_test\.go$')
resource_go=$(ls internal/resource/*.go | grep -v '_test\.go$')

echo "# client: $mod@$version"
echo "# source: $dir"
echo

# Client struct field -> Service type, e.g. "Labels LabelService"
fields=$(awk '/^type Client struct/{f=1;next} f&&/^}/{f=0} f&&/\*[A-Za-z]+Service/{sub(/^\*/,"",$2);print $1" "$2}' "$dir/waroom/client.go")

echo "## client fields (Client struct field -> Service type)"
echo "$fields" | tr ' ' '\t'
echo

# Methods that only delegate to another service, e.g. IncidentService.ListActionItems -> ActionItems.List
aliases=$(awk '
  /^func \(s \*[A-Za-z]+Service\) [A-Z]/ { match($0, /\*[A-Za-z]+\)/); svc=substr($0, RSTART+1, RLENGTH-2); split(substr($0, RSTART+RLENGTH+1), a, "("); m=a[1]; n=0; next }
  m!="" { n++ }
  m!="" && n==1 && /^\treturn s\.client\.[A-Z][A-Za-z]+\.[A-Z][A-Za-z]+\(/ { match($0, /s\.client\.[A-Za-z.]+/); print svc"."m" "substr($0, RSTART+9, RLENGTH-9) }
  /^}/ { m="" }
' $client_go)

# Client calls from cmd/ and internal/resource/, as "Field.Method"
used=$(grep -ohE '\.[A-Z][A-Za-z]+\.[A-Z][A-Za-z]+\(' $cmd_go $resource_go | sed -E 's/^\.//; s/\($//' | sort -u)

echo "## service methods (Service.Method<TAB>status)"
echo "# status: used = called from cmd/ or internal/resource/, unused, alias-of <Field.Method> = delegates to that method"
grep -h '^func (s \*[A-Za-z]*Service) [A-Z]' $client_go \
  | sed -E 's/^func \(s \*([A-Za-z]+)\) ([A-Za-z]+)\(.*/\1 \2/' \
  | sort \
  | while read -r svc method; do
      field=$(echo "$fields" | awk -v s="$svc" '$2==s{print $1}')
      alias=$(echo "$aliases" | awk -v k="$svc.$method" '$1==k{print $2}')
      if echo "$used" | grep -qx "$field.$method"; then
        status=used
      elif [ -n "$alias" ]; then
        status="alias-of $alias"
      else
        status=unused
      fi
      printf '%s.%s\t%s\n' "$svc" "$method" "$status"
    done
echo

echo "## waroomctl: verbs (top-level commands)"
grep -ohE 'rootCmd\.AddCommand\(new[A-Za-z]+Cmd' $cmd_go | sed -E 's/.*new([A-Za-z]+)Cmd/\1/' | tr 'A-Z' 'a-z' | sort
echo

echo "## waroomctl: resources registry (name: verb funcs)"
awk '
  /^var [A-Za-z]+ = Resource\{/ { f=1; name=""; funcs=""; next }
  f && /^\tName: / { match($0, /"[a-z-]+"/); name=substr($0, RSTART+1, RLENGTH-2); next }
  f && /^\t(List|Get|Create|Delete|Edit|Describe): / { split($0, a, ":"); gsub(/[\t ]/, "", a[1]); funcs=funcs" "tolower(a[1]); next }
  f && /^}/ { f=0; print name":"funcs }
' $resource_go | sort
