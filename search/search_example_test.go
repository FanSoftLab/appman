package search

// ExampleWithCli demonstrates searching the Appman catalog interactively.
// It fetches the index from the provided mirror URL, presents a fuzzy finder
// with preview window showing app details, and prints the installation command.
//
// This example requires network access and a TTY for the fuzzy finder interface.
//
// Example usage:
//
//	func main() {
//	    err := search.WithCli("https://g.srev.in/get-appimage")
//	    if err != nil {
//	        log.Fatal(err)
//	    }
//	}
func ExampleWithCli() {
	// This example requires network access and a TTY for interactive fuzzy finding
	_ = WithCli
	// Output:
	// (requires network and TTY)
}
