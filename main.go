package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	mcp "github.com/metoro-io/mcp-golang"
	"github.com/metoro-io/mcp-golang/transport/stdio"
	"tyr.codes/golib/receipt"
)

type PrintArgs struct {
	Text string `json:"text" jsonschema:"required,description=Text to print on the receipt printer. The width of the page is 48 characters. Word wrapping is enabled."`
}

func main() {
	// add tools
	server := mcp.NewServer(stdio.NewStdioServerTransport())
	if err := server.RegisterTool("print", "Print text to a receipt printer", func(ctx context.Context, args PrintArgs) (*mcp.ToolResponse, error) {
		// connect to printer
		printer := receipt.NewPrinter(os.Getenv("PRINTER_ADDR"))

		if err := printer.Connect(); err != nil {
			if errors.Is(err, receipt.ErrPrinterNotConnected) {
			}
			return nil, err
		}
		defer printer.Disconnect()

		if err := printer.PrintWrappedln(args.Text); err != nil {
			return nil, err
		}

		if err := printer.Println("\n\n\n"); err != nil {
			return nil, err
		}

		if err := printer.Cut(); err != nil {
			return nil, err
		}

		return mcp.NewToolResponse(
			mcp.NewTextContent("Printing successful."),
		), nil
	}); err != nil {
		panic(err)
	}

	// ** start application **
	errChan := make(chan error)

	// Wait for SIGINT and SIGTERM (HIT CTRL-C)
	stopSigChan := make(chan os.Signal, 1)
	signal.Notify(stopSigChan, syscall.SIGINT, syscall.SIGTERM)

	// start mcp server
	go func(s *mcp.Server, errChan chan error) {
		log.Println("starting mcp server")
		err := s.Serve()
		if err != nil {
			errChan <- fmt.Errorf("mcp server: %s", err.Error())
		}
	}(server, errChan)

	// wait for event
	select {
	case sig := <-stopSigChan:
		log.Printf("got signal: %s", sig.String())
	case err := <-errChan:
		panic(err)
	}

	log.Println("done")
}
