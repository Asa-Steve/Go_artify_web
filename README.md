# ASCII Art Web

A web-based graphical user interface for the Go_artify_web project. Built as a Go application with an HTMX-powered front-end, it provides a seamless, terminal-like experience for creating and managing custom text banners.

## Features
- **Responsive & Dynamic UI**: Functions flawlessly across both desktop and mobile devices.
- **Terminal Emulation**: The sleek design features a terminal-prompt feel with real-time text synchronization.
- **Multiple Banner Fonts**: Switch instantly between styles like standard, shadow, thinkertoy, graffiti, and more.
- **Copy,Download & Delete Functionality**: Single-click actions to pull outputs to your clipboard for sharing, or easily remove them.
- **Horizontal Overflow Support**: Easily handles wide or multi-line art outputs by naturally allowing horizontal scrolling instead of scrambling your art.

## Authors username
- sasadu
- vokpe

## Setup and Installation

1. Ensure you have [Go](https://go.dev/) installed on your machine.
2. Clone the repository and navigate into it:
   ```bash
   git clone https://github.com/Asa-Steve/Go_artify_web.git
   cd Go_artify_web
   ```
3. Run the Go server directly:
   ```bash
   go run .
   ```
4. Open your browser and navigate to the application (typically `http://localhost:8080`).

## Usage
Simply type into the "ENTER Command" textarea. Your typed characters, including newline returns (`\n`), are mirrored onto the interface. Select your desired font style down below and click "Submit" to render the output dynamically!

