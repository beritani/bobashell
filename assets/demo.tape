# Records assets/demo.gif. Run from the repo root: vhs assets/demo.tape
Output assets/demo.gif

Require go

Set Shell "bash"
Set FontSize 18
Set Width 1000
Set Height 560
Set Padding 24
Set Theme "Catppuccin Mocha"
Set TypingSpeed 60ms
Set WindowBar Colorful

Hide
Type "go build -o /tmp/bobashell-demo ./examples/basic && clear && USER=sean /tmp/bobashell-demo"
Enter
Sleep 4s
Show

Sleep 1s
Type "help"
Sleep 400ms
Enter
Sleep 2s

Type "greet boba"
Sleep 400ms
Enter
Sleep 1s

Type "greet --shout bubble tea"
Sleep 400ms
Enter
Sleep 1.5s

Type "cd projects/bobashell"
Enter
Sleep 800ms
Type "pwd"
Enter
Sleep 1.5s

Type "count -n 20"
Enter
Sleep 2.2s
Ctrl+C
Sleep 1.5s

# tab accepts the suggested command name
Type "pi"
Sleep 600ms
Tab
Sleep 500ms
Enter
Sleep 1s
Down
Sleep 500ms
Down
Sleep 500ms
Up
Sleep 500ms
Enter
Sleep 2s

Up
Sleep 400ms
Up
Sleep 400ms
Up
Sleep 1s
Ctrl+C
Sleep 500ms

Type "exit"
Sleep 400ms
Enter
Sleep 1s
