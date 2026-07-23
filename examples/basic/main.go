package main

import (
	"fmt"
	"log"

	"github.com/dinaerteneto/listunsub"
)

func main() {
	// Example: parse a List-Unsubscribe header from a real email.
	listUnsub := "<mailto:unsub@substack.com>, <https://example.substack.com/unsubscribe>"
	listUnsubPost := "List-Unsubscribe=One-Click"

	result, err := listunsub.Parse(listUnsub, listUnsubPost)
	if err != nil {
		log.Fatalf("parse failed: %v", err)
	}

	fmt.Printf("Mailto URI: %s\n", result.MailtoURI)
	fmt.Printf("HTTP URL:   %s\n", result.HTTPURL)
	fmt.Printf("One-click:  %v\n", result.SupportsOneClick)
}
