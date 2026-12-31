# utuimp privacy policy

This policy applies to the utuimp desktop and terminal music player, starting
with version 5.0. For privacy questions or requests, email
[utuimp.privacy@gmail.com](mailto:utuimp.privacy@gmail.com). The maintainers use
your email address and any information you send to respond to your request.

## What stays on your device

utuimp stores settings, configured music folders, local favorites and playlists,
recent playback and links, and application caches on your device. If you connect a
service, its access, refresh or session tokens and any app credentials you
configure, such as a client secret or MusicKit developer token, can be stored in
`config.json`. utuimp mirrors some of these fields in a local
`credentials.json` backup. Sign-in takes place with the provider in your
browser where applicable.

If you configure YouTube cookies, utuimp can read your exported cookie file for
requests to YouTube Music. It passes a temporary copy of the file to yt-dlp and
removes that copy when the operation finishes normally. If you select a browser
instead, utuimp asks yt-dlp to read the browser's cookies. Cookies can grant
access to your account. Treat them like credentials.

On Windows, the default configuration directory is `%APPDATA%\utuimp` and
the cache is under `%LOCALAPPDATA%\utuimp`. See [configuration](docs/configuration.md)
and [uninstalling](docs/install.md#uninstalling) for paths and reset instructions
on other platforms. Access to these files depends on your operating system
and filesystem permissions. Keep configuration and credentials private.

## What goes to other services

utuimp has no analytics or automatic diagnostic upload to the project. Network
services receive the information needed for the features you use and can see the
network address and other connection information associated with their requests.
Their privacy policies govern their handling of that information.

- **Music services.** Apple Music, Yandex Music, Spotify, SoundCloud and YouTube
  receive requests for sign-in, searches, artwork, playback or library features
  as applicable. These requests may include account tokens or cookies, searches
  and track or playlist identifiers. Changes you make to a provider's library
  are sent to that provider. External playback tools such as librespot,
  yt-dlp and FFmpeg can also contact the relevant service or media host.
- **Lyrics and radio.** Lyrics lookup can send track metadata to LRCLIB, NetEase
  or lyrics.ovh. Lyric translation can send lyric text and the target language
  to Google. Radio search goes to Radio Browser. Opening a station or media
  link connects to the site and stream hosts.
- **Updates and playback components.** utuimp checks GitHub for releases unless
  you use `--no-update`. When Apple Music needs to fetch Widevine, it can contact
  Mozilla or GitHub to locate the component and Google to download it.
- **Last.fm.** Connecting your account with `utuimp auth lastfm login` enables
  sending listening activity to Last.fm. This includes the track and artist,
  the album and duration when available, and the playback start time for
  scrobbles. Use `utuimp auth lastfm logout` to stop future submissions.
- **Discord.** Rich Presence is off until you enable **Discord status** in
  `utuimp setup discord`. While it is on, utuimp sends the track title,
  artist, album, artwork link when available, and playback timing to the local
  Discord app. Discord can show that activity on your profile. Switch the
  setting off to stop sharing and clear the active presence, or use
  `--no-discord` to skip sharing for a single run.

## Diagnostics, retention and deletion

The `--debug` option writes diagnostics and crash reports to `debug.log`
in the utuimp cache directory. Logs can contain track details, URLs, paths
or other private information. Review and redact them before sharing. You can
delete the log after closing utuimp.

Local settings, credentials and library files can remain after uninstalling.
To clear them, close utuimp and delete its configuration and cache directories.
If you chose a separate configuration file or exported browser cookies to a
separate location, manage those files separately. To stop using cookies without
deleting the original export, clear the YouTube cookies setting.

For service-specific sign-out and account switching, see [Services](docs/services.md).
You can revoke account access with the provider. To remove account activity or
library changes already sent to a service, use that service's controls.
