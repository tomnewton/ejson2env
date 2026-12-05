[![Build Status](https://travis-ci.org/Shopify/ejson2env.svg?branch=master)](https://travis-ci.org/Shopify/ejson2env)
[![Go Report Card](https://goreportcard.com/badge/github.com/Shopify/ejson2env)](https://goreportcard.com/report/github.com/Shopify/ejson2env)

# ejson2env

`ejson2env` is a tool to simplify storing secrets that should be accessible in the shell environment in your git repo. `ejson2env` is based on the [ejson library](https://github.com/Shopify/ejson) and extends the `ejson` file format.

`ejson2env` exports all of the values in the `environment` object in the `ejson` file to the shell environment.

For example, with the below `ejson` file:

```json
{
    "_public_key": "<public key here>",
    "environment": {
        "SECRET_SHELL_VARIABLE": "<encrypted data>"
    }
}
```

Running:

```shell
$ ejson2env test.ejson
```

Would result in the following output:

```
export SECRET_SHELL_VARIABLE=<decrypted data>
```

You can then have your shell evaluate this output. Keep the command substitution double-quoted to prevent word splitting and filename expansion before `eval` parses the output:

```shell
$ eval "$(ejson2env test.ejson)"
```

## EJSON v2 and GitHub Actions

This fork reads legacy v1 files and post-quantum v2 files. To create a v2 key with ejson 1.7.0, run `ejson keygen --pqc -w` and use its public key as `_public_key`. The command writes the private key under its `ejv2-` key ID in the key directory. Point `--keydir` or `EJSON_KEYDIR` at that directory, or supply the private key with `--key-from-stdin`.

In a GitHub Actions shell step, capture the generated shell code before evaluating it so a decryption error fails the step:

```sh
exports=$(ejson2env --gh-mask-sensitive --gh-export-to-env secrets.ejson) || exit 1
eval "$exports"
```

`--gh-mask-sensitive` registers each secret with the runner before exporting it. Underscore-prefixed keys are public, including when `--trim-underscore` is used. Add `--gh-export-to-env` to make the variables available to subsequent steps.

## Installing the fork

Download the binary, OS package, or Ruby gem for your platform from the [fork’s GitHub releases](https://github.com/tomnewton/ejson2env/releases).

## Contributing

Please review the [Contributing document](CONTRIBUTING.md) if you are
interested in helping improve ejson2env!
