#!/bin/bash

# $1: current input from rofi
# ROFI_RETV: 1 if Enter pressed

CLI="/usr/local/bin/filtR-cli"

# If Enter is pressed, we copy the result part of the selected line
if [ "$ROFI_RETV" -eq 1 ]; then
    # The selected line looks like "EncoderName: Result"
    # We extract everything after the first ": "
    RESULT=$(echo "$1" | sed 's/^[^:]*: //')
    if [ -n "$RESULT" ]; then
        if [ -n "$WAYLAND_DISPLAY" ]; then echo -n "$RESULT" | wl-copy; else echo -n "$RESULT" | xclip -selection clipboard; fi
        notify-send "filtR" "Copied payload to clipboard" -i security-high
    fi
    exit 0
fi

# Mode selection (Encode/Decode) - default to Encode if not set
MODE=${MODE:-Encode}
DECODE_FLAG=""
[ "$MODE" == "Decode" ] && DECODE_FLAG="-d"

# Update header message
echo -e "\0prompt\x1f$MODE Mode"
if [ -z "$1" ]; then
    echo -e "\0message\x1fType your text to see all encodings..."
else
    echo -e "\0message\x1fSelect an item and press Enter to copy"
    
    # Generate the list of all results
    ENCODERS=$("$CLI" -l)
    while read -r name; do
        RES=$("$CLI" $DECODE_FLAG -e "$name" "$1" 2>/dev/null)
        echo "$name: $RES"
    done <<< "$ENCODERS"
fi
