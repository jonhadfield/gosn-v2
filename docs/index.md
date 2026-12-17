# guides
- [registration](#registration)
- [authentication](#authentication)
- [syncing](#syncing)

These snippets match the post-split packages (`auth`, `session`, `items`,
`common`). Prefer the [README quick start](../README.md#quick-start) and
[pkg.go.dev](https://pkg.go.dev/github.com/jonhadfield/gosn-v2) for full
examples.

## registration

The registration flow is documented [here](https://standardfile.org/#api-auth).

```go
rIn := auth.RegisterInput{
	Email:    "someone@example.com",
	Password: "mysecret",
}
token, err := rIn.Register()
```

## authentication

The authentication flow is documented [here](https://standardfile.org/#api-auth).

Authentication always requires an identifier (email address) and password.
If MFA (Multi Factor Authentication) has been set then a second request needs
to be made that includes the token name and value.

### without MFA

```go
so, err := auth.SignIn(auth.SignInInput{
	HTTPClient: common.NewHTTPClient(),
	Email:      "someone@example.com",
	Password:   "mysecret",
	APIServer:  common.APIServer,
})
```

### with MFA

Make the same initial call as above. If MFA is configured for the user:

- an error path returns with `TokenName` set to the MFA token field name
- no usable session tokens are returned yet

Then retry with the token name and value:

```go
so, err = auth.SignIn(auth.SignInInput{
	HTTPClient: common.NewHTTPClient(),
	Email:      "someone@example.com",
	Password:   "mysecret",
	APIServer:  common.APIServer,
	TokenName:  so.TokenName,
	TokenVal:   "<token value>",
})
```

### authentication output

Successful authentication returns a `SignInOutput` containing a
`SignInResponseDataSession`. Build a `*session.Session` from that (or call
`cache.ImportSession`) before syncing. The session must be passed with every
`items.Sync` or `cache.Sync` call.

## syncing

Syncing both retrieves remote changes and pushes local encrypted items in one
API flow via `items.Sync` (or `cache.Sync` when using the local database).

### getting items

```go
out, err := items.Sync(items.SyncInput{Session: sess})
if err != nil {
	log.Fatal(err)
}
decrypted, err := out.Items.DecryptAndParse(sess)
```

### putting items

Create a note, encrypt it, then sync with `Items` set:

```go
note, err := items.NewNote("My note", "some content", nil)
if err != nil {
	log.Fatal(err)
}
enc, err := items.Items{&note}.Encrypt(sess, sess.DefaultItemsKey)
if err != nil {
	log.Fatal(err)
}
out, err := items.Sync(items.SyncInput{
	Session: sess,
	Items:   enc,
})
```
