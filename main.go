// Command techo5-pixel is a TECHO5 add-on that turns an Echo Show's screen into a panel of big LEDs:
// a pixel clock, information rows, what plays, and messages from Home Assistant.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/HuskerMinion/techo5-pixel/internal/app"
	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

func main() {
	log.SetFlags(0)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	if err := run(ctx); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	sock := os.Getenv(addonapi.EnvSocket)
	if sock == "" {
		return fmt.Errorf("%s is not set: start it from the device, or from techo5-addon-fake", addonapi.EnvSocket)
	}
	dialCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	client, err := addonapi.Dial(dialCtx, sock)
	if err != nil {
		cancel()
		return err
	}
	defer client.Close()
	a, err := app.New(client, client.Welcome(), os.Getenv("TECHO5_ADDON_STATE"))
	if err != nil {
		cancel()
		return err
	}
	screenCh := client.WatchScreen()
	err = a.Init(dialCtx, time.Now())
	cancel()
	if err != nil {
		return err
	}
	return app.Loop(ctx, a, client.Events(), screenCh, client.Done())
}
