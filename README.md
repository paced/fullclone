# fullclone

Simple CLI tool to clone repositories for GitHub or Forgejo accounts

## Getting Started

```sh
go install github.com/paced/fullclone/cmd/fullclone@latest
```

Look in the [tags](https://github.com/paced/fullclone/tags) for other rolling tags or
specific tags on which to pin.

## Why?

It's annoying to have to create a repo then remember to clone it yourself, especially if you use
custom SSH hosts and/or have multiple accounts across GitHub or your own Forgejo instances.

## How does it work?

Each account you want to regularly clone/check from must have an API key from that service, and your
system needs to be able to clone those repositories normally (meaning the SSH key must exist, your
SSH config is properly set up, and probably that your SSH agent has registered the keys).

Each entry should be something like this in your SSH config:

```txt
Host gh-paced
  HostName ssh.github.com
  Port 443
  User git
  IdentityFile ~/.ssh/github/paced
  IdentitiesOnly yes
  AddKeysToAgent yes
```

After regularly cloning works, interactively provide the config once through `fullclone config`.
It then is stored on disk as a 0600-permissioned file.

Each entry looks something like this:

```json
{
  "provider": "github",
  "url": "only_used_by_forgejo_providers",
  "user": "<user>",
  "ssh-host": "gh-<user>",
  "api_key": "<snip>",
  "directory": "~/projects/<user>"
}
```

Tool-provided defaults are: `gh-<user>` for GitHub, `fj-<user>` for Forgejo, the same URL as last
time if setting up a new Forgejo entry, `~/projects/<user>` for the project directory, so you can
usually just press `Enter` through setup.

Your API key should be read-only; the tool only needs it to know about your private repos.

Next, the CLI tool only has one other command: `fullclone run` which:

1. Iterates all accounts on the config to retrieve all of the non-archived repositories by name,
   skipping any repository whose topics contain `skip` or `skip-fullclone`.
2. Internally, combines entries with the same `user` config and checks for duplicated names. If
   there are, the duplicated names are prefixed with `gh-`/`fj-`. If there are still duplications,
   the user is appended too, e.g., `gh-paced-dotfiles`.
3. Based on the expected names and their expected locations on disk, the tool checks if those
   directories already exist by name: no inspection of the repo or anything else.
4. If the repo does not exist on disk, it is cloned. If it does, it is skipped.
