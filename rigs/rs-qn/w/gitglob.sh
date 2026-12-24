cd "$(dirname "$0")" || exit 1
d=$(mktemp -d ./gXXXX); cd "$d" || exit 1
git init -q .
touch 'a*' ab ac ':x' ./-x.md
git add -A
echo "--- git rm --cached 'a*'"; git rm --cached 'a*'
git add -A
echo "--- git rm --cached :x"; git rm --cached :x
echo "--- git rm --cached ./-x.md"; git rm --cached ./-x.md
cd ..; rm -rf "$d"
