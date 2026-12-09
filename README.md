# Art Decoder (Web Interface)

A web interface and HTTP server written in Go that converts encoded strings into text-based art using Run Length Encoding (RLE), and vice versa.

## Table of contents
- [Features](#feats)
- [Installation](#install)
- [Usage](#use)
- [Project structure](#struct)
- [Bonuses implemented](#bonus)

## Features {#feats}

- **Decoding:** Expands valid RLE grioups (e.g, ``[5 #]`` becomes ``#####``) while strictly validating malformed inputs.

- **Encoding (optimised):** Converts raw text back into RLE format on the server. It only uses groups when the encoded string is strictly shorter than the raw string.

- **Recursive Mode:** Supports nested RLE group expansion (e.g., ``[2 [2 a]]``) and multi-pass compression (e.g., ``[2 [6 a][6 b]]``).

- **Web Interface & HTTP API:** Serves a styled HTML interface on ``GET /`` (``200 OK``) and processes submissions on ``POST /decoder`` (``202 Accepted`` on valid input, ``400 Bad Request`` on malformed input).

## Installation {#install}

Through Gitea:
```bash
git clone https://gitea.kood.tech/Claudia-Komaroff/interface.git
cd interface
go build -o art-interface .
```

Through Github:
```bash
git clone https://github.com/LadyTachyon/Hive10--Art-Interface.git
cd decoder
go build -o art-decoder .
```

## Usage {#use}

```bash
go run server.go
```
or
```bash
./art-interface
```
Once running, open ``http://localhost:8080`` in your browser.

### Using the Web Interface
1. Select **Decode** or **Encode** under **Mode**.
2. Optionally toggle **Recursive** for nested decoding or multi-pass encoding.
3. Paste or type your text into the **Input** panel and click **Submit**
4. View the generated art or encoded string in the **Result** panel, adjust text size with the **Zoom** slider, or copy the result with the **Copy** button.

## Project Structure {#struct}

```
.
├── go.mod
├── server.go                  # Server entry point and HTTP listener (:8080)
├── internals/
│   ├── decode.go              # Standard and recursive decode logic
│   ├── encode.go              # Standard and recursive encode logic
│   └── tests/
│       ├── decode_test.go     # Unit tests for decode logic
│       └── encode_test.go     # Unit tests for encode logic
└── web/
    ├── web.go                 # HTTP routes, handlers, and template rendering
    ├── styling/
    │   ├── style.css          # External stylesheet for the web interface
    │   └── images/            # Icons and favicon assets
    ├── template/
    │   └── index.html         # Semantic HTML template
    └── tests/
        └── web_test.go        # HTTP endpoint and status code tests
```

## Bonuses Implemented {#bonus}
1. **External CSS & Visual Styling:** Styled with a custom dark theme, responsive split-panel layout, monospace art output, and iconography via an external stylesheet (``web/styling/style.css``).
2. **Server-Side Optimised Encoder:** Allows switching between decode and encode modes via radio buttons, using a sliding-window algorithm in ``/internals`` to fin the shortest repeating patterns.
3. **Recursive Mode:** Supports encoding and decoding of nested groups directly from the web interface.
4. **Interactive UI Controls:** Includes a live font-size **Zoom** slider, **Clear** button, and a one-click **Copy to clipboard** button with visual confirmation.

## Credits

Claudia Komaroff - ``k-jkomaro``

Gitea: @Claudia-Komaroff

Github: [LadyTachyon](https://github.com/LadyTachyon)