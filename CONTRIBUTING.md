# Contributing

Thank you for considering contributing to ejson2env!

## Getting Started

- Review this document and the [Code of Conduct](CODE_OF_CONDUCT.md).

- Setup a [Go development environment](https://golang.org/doc/install#install)
if you haven't already.

- Get the Shopify version the project by using Go get:

```shell
$ go get -u github.com/Shopify/ejson2env/cmd/ejson2env
```

- Fork this project on GitHub. :octocat:

- Setup your fork as a remote for your project:

```
$ cd $GOPATH/src/github.com/Shopify/ejson2env
$ git remote add <your username> <your fork's remote path>
```

## Work on your feature

- Create your feature branch based off of the `master` branch. (It might be
worth doing a `git pull` if you haven't done one in a while.)

```
$ git checkout master
$ git pull
$ git checkout -b <the name of your branch>
```

- Code/write! :keyboard:

    - If working on code, please run `go fmt` and `golangci-lint` before opening a PR against `main`.

- Push your changes to your fork's remote:

```
$ git push -u <your username> <the name of your branch>
```

## Send in your changes

- Sign the [Contributor License Agreement](https://cla.shopify.com).

- Open a PR against Shopify/ejson2env!

## Releasing

Binaries and packages are built with [GoReleaser](https://goreleaser.com). GoReleaser runs when a new version is tagged.

For this fork, merge the synced `main` into `mask-secrets-release`. Update `VERSION` and the matching heading in `CHANGELOG.md`, and run the tests. Tag the tested release commit with `v` followed by the fork version. Pushing the tag starts the workflow that attaches the binaries, packages, and Ruby gem to the fork’s GitHub release.
