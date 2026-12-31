# BetterPosters for Silo

![Plugin for Silo](https://img.shields.io/badge/plugin%20for-Silo-blueviolet?style=flat-square)
![Version](https://img.shields.io/github/v/release/Panda260/silo-plugin-metadata-betterposters?style=flat-square&label=version)
![License](https://img.shields.io/badge/license-GPL--3.0-success?style=flat-square)

**BetterPosters** brings styled posters from [btttr.cc](https://btttr.cc) to
your [Silo](https://github.com/Silo-Server/silo-server) movie and TV
libraries. You decide which details appear on a poster: trends, quality,
genre, rating and age rating.

## Features

* **Poster badges:** Turn trend badges (Trending, New), quality badges (4K,
  Dolby Vision, Atmos), genre, rating and age rating on or off.
* **Rating sources:** Average, IMDb, TMDB, Rotten Tomatoes, Metacritic,
  Trakt, Letterboxd or Roger Ebert.
* **18 languages:** Poster text follows your library's language, or pick
  one yourself.
* **Lookup by ID:** Uses the IMDb ID Silo already has, or the TMDB ID when a
  title has none.
* **Safe fallback:** Titles btttr.cc doesn't know keep their current poster.
* **Backfill:** Replace all existing posters with one click and watch the
  progress.
* **Per library:** Switch BetterPosters on or off for each library.
* **Part of Silo's metadata:** Runs as an artwork-only provider next to TMDB
  and TVDB, so new titles get their poster when Silo adds them.

---

## Installation

### Step 1: Add the repository
1. Open Silo and sign in as an administrator.
2. Go to **Admin → Integrations → Plugins** and open the **Catalog** tab.
3. Under **Repositories**, click **Add repository**.
4. Enter a **Repository name** (for example `Panda260`) and this
   **Repository URL**, then click **Add**:
   ```
   https://raw.githubusercontent.com/Panda260/silo-plugins/main/manifest.json
   ```

### Step 2: Install the plugin
1. Stay on the **Catalog** tab.
2. Find **BetterPosters** under **Other sources** and click **Install**.

You can also download a binary from the
[releases](https://github.com/Panda260/silo-plugin-metadata-betterposters/releases)
and upload it on the **Catalog** tab under **Install from a file**.

---

## Configuration

1. Go to **Admin → Integrations → Plugins** and open the **Installed** tab.
2. Open **BetterPosters** and scroll to **Settings**.
3. Turn on the badges you want, then choose a rating source and a poster
   language.
4. Click **Save**.

---

## Applying posters

1. Go to **Admin → Libraries → Libraries** and edit your movie or TV
   library.
2. Under **Metadata → Provider Priority**, move **BetterPosters** to the top.
3. Refresh the library's metadata, or use **Refresh Metadata** on a single
   title.

To pick a poster by hand, open a title's **Edit Metadata → Images** and
choose the one marked **BETTERPOSTERS**.

### Replace all posters at once

The **BetterPosters** page in the admin menu switches libraries on or off and
replaces every existing poster, with a progress count. It needs an API key,
because Silo gives plugins no other way to change posters:

1. Go to **Admin → Sign-in & Security → API Keys** and click **Create Key**.
   Choose your administrator account and **Full access**.
2. Enter the key in the plugin's **Settings** under **Libraries and backfill**.
3. Open the **BetterPosters** page and click **Replace all posters**.

All libraries are on by default. Locked posters, such as ones picked by hand,
are kept unless you tick the option to replace them too. The old posters are
not kept, but a title's **Edit Metadata → Images** still offers them.

The key can do everything your account can. The plugin uses it only on your own
Silo server, and you can revoke it once the backfill is done.

---

## Troubleshooting

* **Posters don't change:** Make sure BetterPosters is at the top of the
  library's **Provider Priority**, then refresh the metadata again.
* **Some titles keep their old poster:** btttr.cc has no poster for them yet.
* **The backfill was interrupted:** Saving the plugin's settings or restarting
  Silo stops it. Start it again.
* **An app still shows the old poster:** It has the image cached. Reload the
  page, or clear the app's cache.

## Credits

* Posters and the BetterPosters name: [btttr.cc](https://btttr.cc). This
  unofficial plugin only links to its posters and is not affiliated with it.
* [Better Posters for Jellyfin](https://github.com/neurekadev/better-posters)
  by neurekadev (GPL-3.0): the way poster URLs are built.
* [BetterPosters for Jellyfin](https://github.com/TheAceOfficials/BetterPoster-for-Jellyfin)
  by TheAceOfficials: the idea for this plugin.

## License

Copyright (C) 2026 Panda260

Licensed under the [GNU General Public License v3.0](LICENSE). Versions up to
0.2.0 were released under the MIT License.
