package main

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	"golang.org/x/net/html"
)

var raw = `
<!DOCTYPE html>
<html>
	<body>
		<h1>My First Heading</h1>
			<p>My first paragraph.</p>
			<p>HTML images are defined with the img tag:</p>
			<img src="xxx.jpg" width="104" height="142">
			<script>
        		console.log("Page loaded!");
          		document.getElementById("myButton").addEventListener("click", function () {
            		alert("Button clicked!");
              	});
            </script>
	</body>
</html>
`

func main() {
	url := "https://www.google.com"

	resp, err := http.Get(url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Couldn't fetch: %s", url)
	}

	body := resp.Body

	doc, err := html.Parse(body)
	// doc, err := html.Parse(bytes.NewReader([]byte(raw)))

	if err != nil {
		fmt.Fprintf(os.Stderr, "parse failed: %s\n", err)
		os.Exit(-1)
	}

	words, pics := countWordsAndImages(doc)
	fmt.Printf("%d words and %d image\n", words, pics)
}

func countWordsAndImages(doc *html.Node) (int, int) {
	var words, pics int

	visit(doc, &words, &pics)

	return words, pics
}

func visit(n *html.Node, words, pics *int) {
	if n.Type == html.TextNode {
		*words += len(strings.Fields(n.Data))
	} else if n.Type == html.ElementNode && n.Data == "img" {
		*pics++
	}

	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Data == "script" {
			continue
		}
		visit(c, words, pics)
	}
}
