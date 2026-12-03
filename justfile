
##Copyright © 2026 Joshimore <https://github.com/Joshimore/AlwaysDO_app>


check:
    go fmt ./...
    go build ./...
    go vet ./...

clean:
    rm -f alwaysdo 

build:
    go build -o alwaysdo .
