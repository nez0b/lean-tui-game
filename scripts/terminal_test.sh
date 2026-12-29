#!/bin/bash
# Plays the game in a real terminal (tmux, on its own socket) and checks what is
# on the screen: launch, a mission solved with real Lean, an editor round trip,
# resizing, suspending, quitting, and being ended by a signal.
#
#   scripts/terminal_test.sh FOLDER
#
# FOLDER must not exist yet. The game runs there on its own workspace and save,
# so your answers and progress are not touched. The folder is left for a look.
set -u
[ $# = 1 ] || { echo "usage: $0 FOLDER"; exit 2; }
here=$(cd "$(dirname "$0")/.." && pwd)
mkdir "$1" || exit 1
root=$(cd "$1" && pwd)
sock="voyage-test-$$"
tm() { tmux -L "$sock" -f /dev/null "$@"; }

for pack in core tcs; do
    mkdir -p "$root/packs/$pack"
    for f in "$here/packs/$pack"/* "$here/packs/$pack"/.lake; do
        [ "$(basename "$f")" = workspace ] || ln -s "$f" "$root/packs/$pack/"
    done
done
(cd "$here" && go build -o "$root/voyage" ./cmd/voyage) || exit 1

leave() { # close the game and the shell; the tmux server ends with them
    tm send-keys C-q 2>/dev/null
    sleep 1
    tm send-keys C-u 2>/dev/null
    tm send-keys -l "exit" 2>/dev/null
    tm send-keys Enter 2>/dev/null
}
trap leave EXIT

fail() { echo "FAIL: $1"; tm capture-pane -p; exit 1; }
see() { # wait up to 20 s for a text
    for _ in $(seq 100); do
        tm capture-pane -p | grep -qF -- "$1" && return
        sleep 0.2
    done
    fail "\"$1\" did not appear"
}
keys() { tm send-keys "$@"; sleep 0.15; }
text() { tm send-keys -l "$1"; sleep 0.3; }
modes() { sed 's/-*pendin//' "$1"; } # macOS flips this flag itself while keys wait
restored() { # main screen, mouse off, cursor on
    [ "$(tm display -p '#{alternate_on} #{mouse_any_flag} #{cursor_flag}')" = "0 0 1" ] || fail "the terminal was not put back"
}

tm new-session -d -x 120 -y 36 -c "$root" "env PS1='shell> ' TERM=xterm-256color EDITOR= VISUAL= bash --norc --noprofile"
see "shell>"
text "stty -a > before"; keys Enter
text "./voyage"; keys Enter
see "Begin the voyage"
echo "ok launch"

keys Enter
see "The Kernel Spiral"
keys Escape; sleep 0.5; keys Escape
see "def greeting"
echo "ok first mission"

keys C-p; text "settings"; keys Enter
see "Planet locks"
keys Enter
see "Off"
keys C-p; text "tactics1"; keys Enter
sleep 0.5; keys Escape # the scene on arrival
see "⊢ P → P"
text 'fun\to'; keys Tab
see "fun→"
for _ in 1 2 3 4 5 6; do keys C-z; done
see "⊢ P → P"
echo "ok goal, symbols, undo"

keys C-e # nvim, since no editor is set
sleep 1.5
text ':%s/^  sorry/  intros; skip/'; keys Enter
text ':wq'; keys Enter
see "intros; skip"
echo "ok nvim round trip"
keys C-s
see "Lean stops at the marked line"
file="$root/packs/core/workspace/intro/10_tactics/tactics1.lean"
sed 's/intros; skip/grind/' "$file" > "$root/new.lean"
cat "$root/new.lean" > "$file" # another program writes to it
keys C-s # takes the new text and checks it
see "Mission complete"
echo "ok solved with real Lean"
sleep 0.5; keys Escape

for size in "80 24" "200 50" "60 15" "76 22" "120 36"; do
    set -- $size
    tm resize-window -x "$1" -y "$2"
    sleep 0.5
    if [ "$1" = 60 ]; then see "Please enlarge"; else see "^S Check"; fi
done
echo "ok resize"

keys Escape
see "Planet"
keys C-z
see "shell>"
restored
text "fg"; keys Enter
see "Start mission"
echo "ok suspend and resume"

keys C-q
sleep 1
text 'echo left $?; stty -a > after'; keys Enter
see "left 0"
sleep 0.5
restored
[ "$(modes "$root/before")" = "$(modes "$root/after")" ] || fail "the terminal settings changed"
grep -q '"intro/10_tactics/tactics1"' "$root/save/voyage.json" || fail "progress was not saved"
echo "ok quit"

# A game that gets a signal: the helper shell becomes the game, and its timer
# sends the signal to exactly that process.
text "clear; bash -c '(sleep 4; kill -TERM \$\$) & exec ./voyage'; echo gone; stty -a > after"; keys Enter
see "Continue"
see "gone"
sleep 0.5
restored
[ "$(modes "$root/before")" = "$(modes "$root/after")" ] || fail "the terminal settings changed"
echo "ok ended by a signal"
echo "all good"
