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

const (
	PrintDescription           = "Print text to a receipt printer. The width of the page is 48 characters. Word wrapping is enabled."
	PrintWithHeaderDescription = "Print text to a receipt printer with a bolded header. The width of the page is 48 characters. Word wrapping is enabled."
	PrintWithQRDescription     = "Print text to a receipt printer with a QR code. This is ideal for URLs or other data that can be typically encoded as a QR code."
	PrintWithPDF415Description = "Print text to a receipt printer with a PDF415 barcode. This will not often be used. Use this option if the user asks for an encoded printout."
)

func main() {
	// add tools
	server := mcp.NewServer(stdio.NewStdioServerTransport())
	if err := server.RegisterTool("print", PrintDescription, printReceipt); err != nil {
		panic(err)
	}
	if err := server.RegisterTool("print_with_header", PrintWithHeaderDescription, printWithHeaderReceipt); err != nil {
		panic(err)
	}
	if err := server.RegisterTool("print_with_qr", PrintWithQRDescription, printWithQRReceipt); err != nil {
		panic(err)
	}
	if err := server.RegisterTool("print_with_pdf415", PrintWithPDF415Description, printWithPDF415Receipt); err != nil {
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

type PrintArgs struct {
	Text string `json:"text" jsonschema:"required,description=Text to print on the receipt printer. The width of the page is 48 characters. Word wrapping is enabled."`
}

func printReceipt(_ context.Context, args PrintArgs) (*mcp.ToolResponse, error) {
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
}

type PrintWithHeaderArgs struct {
	Header string `json:"header" jsonschema:"required,description=Header to print in bold on the receipt printer. The width of the page is 48 characters. Word wrapping is enabled."`
	Text   string `json:"text" jsonschema:"required,description=Text to print on the receipt printer. The width of the page is 48 characters. Word wrapping is enabled."`
}

func printWithHeaderReceipt(_ context.Context, args PrintWithHeaderArgs) (*mcp.ToolResponse, error) {
	// connect to printer
	printer := receipt.NewPrinter(os.Getenv("PRINTER_ADDR"))

	if err := printer.Connect(); err != nil {
		if errors.Is(err, receipt.ErrPrinterNotConnected) {
		}
		return nil, err
	}
	defer printer.Disconnect()

	if err := printer.PrintWrappedln(receipt.Emphasize(args.Header)); err != nil {
		return nil, err
	}
	if err := printer.PrintWrappedln(""); err != nil {
		return nil, err
	}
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
}

type PrintWithQRArgs struct {
	Text string `json:"text" jsonschema:"required,description=Text to print on the receipt printer. The width of the page is 48 characters. Word wrapping is enabled."`
	QR   string `json:"qr" jsonschema:"required,description=Data for the QR code to print on the receipt printer. This is ideal for URLs or other data that can is typically encoded as a QR code."`
}

func printWithQRReceipt(_ context.Context, args PrintWithQRArgs) (*mcp.ToolResponse, error) {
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
	if err := printer.PrintWrappedln(""); err != nil {
		return nil, err
	}
	if err := printer.StoreQRCodeData([]byte(args.QR)); err != nil {
		return nil, err
	}
	if err := printer.PrintQRCodeSymbol(); err != nil {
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
}

type PrintWithPDF415Args struct {
	Text    string `json:"text" jsonschema:"required,description=Text to print on the receipt printer. The width of the page is 48 characters. Word wrapping is enabled."`
	Barcode string `json:"barcode" jsonschema:"required,description=Barcode to print on the receipt printer. This is ideal for tracking numbers or other data that can be typically encoded as a barcode."`
}

func printWithPDF415Receipt(_ context.Context, args PrintWithPDF415Args) (*mcp.ToolResponse, error) {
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
	if err := printer.PrintWrappedln(""); err != nil {
		return nil, err
	}
	if err := printer.StorePDF415Data([]byte(args.Barcode)); err != nil {
		return nil, err
	}
	if err := printer.PrintPDF415Symbol(); err != nil {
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
}
