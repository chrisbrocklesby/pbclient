package main

import (
	"fmt"
	"net/url"
	"os"

	"github.com/chrisbrocklesby/pbclient"
)

func main() {
	client := pbclient.New("http://127.0.0.1:8090")

	if err := client.Login("users", "test@example.com", "secret123"); err != nil {
		panic(err)
	}

	created, err := client.Post("/api/collections/tasks/records", map[string]any{
		"title": "Hello",
		"done":  false,
	})
	if err != nil {
		panic(err)
	}

	fmt.Println("CREATED:", pbclient.Item(created)["id"], pbclient.Item(created)["title"])

	f, err := os.Open("./test.png")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	uploaded, err := client.Post("/api/collections/tasks/records", map[string]any{
		"title": "With image",
		"image": f,
	})
	if err != nil {
		panic(err)
	}

	fmt.Println("UPLOADED:", pbclient.Item(uploaded)["id"], pbclient.Item(uploaded)["title"])

	q := url.Values{}
	q.Set("sort", "-created")
	q.Set("perPage", "5")

	list, err := client.Get(pbclient.Query("/api/collections/tasks/records", q))
	if err != nil {
		panic(err)
	}

	item, err := client.Get("/api/collections/tasks/records/" + pbclient.Item(created)["id"].(string))
	if err != nil {
		panic(err)
	}

	fmt.Println("ITEM:", pbclient.Item(item)["id"], pbclient.Item(item)["title"])

	for _, row := range pbclient.Items(list) {
		fmt.Println("LIST:", row["id"], row["title"])
	}
}
