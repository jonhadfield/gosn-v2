## about

This package persists encrypted Standard Notes items to a local
[bbolt](https://github.com/etcd-io/bbolt) key-value store and syncs only deltas
on subsequent calls.

Take a backup before using with real data and report any issues you find.

## usage

Sign in with `auth`, open a cache session, sync, then read items from the local
store. An empty path puts the database under the user's home directory.

```go
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/jonhadfield/gosn-v2/auth"
	"github.com/jonhadfield/gosn-v2/cache"
	"github.com/jonhadfield/gosn-v2/common"
	"github.com/jonhadfield/gosn-v2/items"
)

func main() {
	so, err := auth.SignIn(auth.SignInInput{
		HTTPClient: common.NewHTTPClient(),
		Email:      os.Getenv("SN_EMAIL"),
		Password:   os.Getenv("SN_PASSWORD"),
		APIServer:  common.APIServer,
	})
	if err != nil {
		log.Fatal(err)
	}

	cs, err := cache.ImportSession(&so.Session, "")
	if err != nil {
		log.Fatal(err)
	}

	cso, err := cache.Sync(cache.SyncInput{Session: cs})
	if err != nil {
		log.Fatal(err)
	}
	defer cso.DB.Close()

	var cached cache.Items
	if err = cso.DB.All(&cached); err != nil {
		log.Fatal(err)
	}

	parsed, err := cached.ToItems(cs)
	if err != nil {
		log.Fatal(err)
	}

	for _, i := range parsed {
		if note, ok := i.(*items.Note); ok {
			fmt.Println(note.Content.Title)
		}
	}
}
```

`cache.Sync` may skip the network call when nothing local needs pushing and the
stored sync token is recent. Set `AlwaysSync: true` when changes from other
clients must be visible immediately. See the main README section "Syncing
through the local cache" for sync suppression, retries, and session persistence.
