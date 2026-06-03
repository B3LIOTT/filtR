#!/bin/bash

DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" &> /dev/null && pwd )"
THEME="$DIR/filtr-rofi.rasi"
CLI="/usr/local/bin/filtR-cli"

# 1. Select Mode
MODE=$(echo -e "Encode\nDecode" | rofi -dmenu -theme "$THEME" -p "Mode" -mesg "Select operation")
[ -z "$MODE" ] && exit 0
DECODE_FLAG=""
[ "$MODE" == "Decode" ] && DECODE_FLAG="-d"

ENCODER=""
INPUT=""

while true; do
    # If no encoder selected, ask for one
    if [ -z "$ENCODER" ]; then
        ENCODER=$("$CLI" -l | rofi -dmenu -theme "$THEME" -p "Select Algo" -mesg "Pick an algorithm (Current text: ${INPUT:-(empty)})")
        [ -z "$ENCODER" ] && exit 0
    fi

    # Calculate result
    if [ -n "$INPUT" ]; then
        RESULT=$("$CLI" $DECODE_FLAG -e "$ENCODER" "$INPUT" 2>&1)
    else
        RESULT="(waiting for input...)"
    fi

    # Show live editor
    # Escape -> Go back to algo selection (INPUT is preserved)
    # Enter -> Copy and exit
    NEW_INPUT=$(echo "" | rofi -dmenu \
        -theme "$THEME" \
        -theme-str 'listview { enabled: false; }' \
        -p "$ENCODER ($MODE)" \
        -filter "$INPUT" \
        -format "f" \
        -mesg "RESULT:
$RESULT")

    # If user pressed Escape: clear encoder to trigger re-selection but KEEP input
    if [ $? -ne 0 ]; then
        ENCODER=""
        continue
    fi

    # If Enter was pressed (input didn't change but Enter was hit)
    if [ "$NEW_INPUT" == "$INPUT" ] && [ -n "$INPUT" ]; then
        if [ -n "$WAYLAND_DISPLAY" ]; then echo -n "$RESULT" | wl-copy; else echo -n "$RESULT" | xclip -selection clipboard; fi
        notify-send "filtR" "Payload copied ($ENCODER)" -i security-high
        exit 0
    fi

    INPUT="$NEW_INPUT"
done
