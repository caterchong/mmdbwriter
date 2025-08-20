// asn-writer is an example of how to create an ASN MaxMind DB file from the
// GeoLite2 ASN CSVs. You must have the CSVs in the current working directory.
package main

import (
	"bufio"
	"flag"
	"log"
	"net"
	"os"
	"strings"

	"github.com/maxmind/mmdbwriter"
	"github.com/maxmind/mmdbwriter/mmdbtype"
)

func main() {
	// add args --input and --output
	// input file is required
	// output file is optional, default is out.mmdb
	input := flag.String("input", "", "input file")
	output := flag.String("output", "out.mmdb", "output file")
	flag.Parse()

	if *input == "" {
		log.Fatal("input file is required")
	}

	writer, err := mmdbwriter.New(
		mmdbwriter.Options{
			DatabaseType: "My-ASN-DB",
			RecordSize:   24,
		},
	)
	if err != nil {
		log.Fatal(err)
	}

	fh, err := os.Open(*input)
	if err != nil {
		log.Fatal(err)
	}
	scanner := bufio.NewScanner(fh)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		_, network, err := net.ParseCIDR(line)
		if err != nil {
			log.Fatal(err)
		}

		record := mmdbtype.Map{
			"deny": mmdbtype.Bool(true),
		}
		writer.Insert(network, record)
	}

	fw, err := os.Create(*output)
	if err != nil {
		log.Fatal(err)
	}

	_, err = writer.WriteTo(fw)
	if err != nil {
		log.Fatal(err)
	}

}
