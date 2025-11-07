#/bin/bash
echo "🟢create setup"
APP_MODE=setup  go build -tags netgo -ldflags '-X main.mode=setup' -buildvcs=false -o setup
echo "🟢create delete_page"
APP_MODE=delete_page  go build -tags netgo -ldflags '-X main.mode=options' -buildvcs=false -o options
echo "🟢create mybot-reels"
APP_MODE=run  go build -tags netgo -ldflags '-X main.mode=run' -buildvcs=false -o mybot-reels
