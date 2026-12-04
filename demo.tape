# Record with: vhs demo.tape
# Requires: vhs, ttyd, ffmpeg, Go

Output demo.gif

Require go
Require python3

Set Shell "bash"
Set FontSize 16
Set Width 1500
Set Height 750
Set Padding 20
Set Theme "Catppuccin Mocha"
Set TypingSpeed 70ms

# Hidden setup: build the binary and open a few demo listeners
Hide
Type "go build -o PortWarden . && (python3 -m http.server 8080 >/dev/null 2>&1 &) && (python3 -m http.server 8081 >/dev/null 2>&1 &) && sleep 1 && clear"
Enter
Sleep 8s
Show

Type "./PortWarden"
Enter
Sleep 2s

# Move through the table
Down 3
Sleep 600ms
Down 2
Sleep 600ms
Type "k"
Sleep 400ms
Type "j"
Sleep 400ms
Up 4
Sleep 1s

# Live filter
Type "/"
Sleep 500ms
Type "http.server"
Sleep 1500ms
Enter
Sleep 1s
Down 1
Sleep 1s

# Clear the filter and quit
Escape
Sleep 1s
Type "q"
Sleep 500ms

# Hidden cleanup
Hide
Type "pkill -f 'http.server 808'; rm -f PortWarden"
Enter
Sleep 500ms
