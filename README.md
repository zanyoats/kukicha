# Kukicha

A music library, organizer, and streaming server written in Go. Features include:

- Playback from local disk and S3-compatible storage
- Radio stations that play a shuffled sequence of tracks from your library for a selected artist, genre, or style (subgenre), without AI or a recommendation engine
- Genre and artwork lookup from Discogs and MusicBrainz
- Custom artist mapping rules to organize artists the way you want

## Getting started

Download and extract the release for your platform, then set a login
passphrase and a key for signing browser sessions.

```sh
export KUKICHA_PASSPHRASE='your passphrase'
export KUKICHA_JWT_SECRET="$(openssl rand -base64 32)"
./kukicha
```

Save the generated key and reuse it when restarting Kukicha to keep
existing sessions valid.

Open http://localhost:4533 and sign in with your passphrase.

## Configuration

Kukicha creates its configuration file and database on first startup.

For Discogs metadata lookups, generate a personal access token in your
[Discogs developer settings](https://www.discogs.com/settings/developers).
Set `DISCOGS_TOKEN` in the environment that starts Kukicha.

Run `./kukicha --help` to see the configuration location and setup
instructions. Running with any argument displays help without starting
the server or creating files.

## Development

Building from source requires Go, a C compiler, ICU and libjpeg-turbo 3 or
newer with the TurboJPEG headers and library. On macOS, install the native
libraries with `brew install icu4c jpeg-turbo`.

```sh
make run
```

The original Python prototype is available at the `python-prototype` tag.

Kukicha uses [libjpeg-turbo](libjpeg-turbo-LICENSE.txt) for cover images
that Go's JPEG decoder cannot read. This software is based in part on the
work of the Independent JPEG Group.
