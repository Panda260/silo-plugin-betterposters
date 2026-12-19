# BetterPosters for Silo

![Plugin for Silo](https://img.shields.io/badge/plugin%20for-Silo-blueviolet?style=flat-square)
![Version](https://img.shields.io/github/v/release/Panda260/silo-plugin-betterposters?style=flat-square&label=version)
![License](https://img.shields.io/badge/license-MIT-success?style=flat-square)

**BetterPosters** brings styled posters from [btttr.cc](https://btttr.cc) to
your [Silo](https://github.com/Silo-Server/silo-server) movie and TV
libraries. Each poster can carry badges for trends, quality, genre, rating
and age rating, for a clean streaming-service look.

## Features

* **Poster badges:** Turn trend badges (Trending, New), quality badges (4K,
  Dolby Vision, Atmos), genre, rating and age rating on or off.
* **Rating sources:** Average, IMDb, TMDB, Rotten Tomatoes, Metacritic,
  Trakt, Letterboxd or Roger Ebert.
* **18 languages:** Poster text follows your library's language, or pick
  one yourself.
* **Smart matching:** Uses the IMDb ID and falls back to the TMDB ID.
* **Safe fallback:** Titles btttr.cc doesn't know keep their current poster.
* **Native integration:** Works as a Silo metadata provider. No scripts or
  cron jobs needed.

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
[releases](https://github.com/Panda260/silo-plugin-betterposters/releases)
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

---

## Troubleshooting

* **Posters don't change:** Make sure BetterPosters is at the top of the
  library's **Provider Priority**, then refresh the metadata again.
* **Some titles keep their old poster:** btttr.cc has no poster for them yet.
* **Old posters still show:** Clear your browser or app cache.

## Disclaimer

This is an unofficial community plugin. All poster artwork is provided by
[btttr.cc](https://btttr.cc). Licensed under MIT.
