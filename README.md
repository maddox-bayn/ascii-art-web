# ASCII Art Web

A web application that renders ASCII art through a browser interface, built with Go's standard library and served over HTTP.

## Description

ASCII Art Web takes text input from the user, converts it into ASCII art using one of three banner styles, and displays the result in the browser. Users can also download their generated ASCII art as a `.txt`, `.md` or `csv`  file.

## Project Structure

```
ascii-art-web/
├── banners/
│   ├── shadow.txt
│   ├── standard.txt
│   └── thinkertoy.txt
├── functions/
│   ├── handle_ascii_art.go   # Core ASCII art generation logic
│   ├── handle_template.go    # HTML template renderer
│   ├── handler.go            # HTTP route handlers
│   └── input_validation.go   # Input sanitization and validation
├── statics/
│   ├── bi.jpg
│   └── style.css
├── templates/
│   ├── about.html
│   └── index.html
├── Dockerfile
├── go.mod
├── main.go
└── README.md
```

## Features

- Convert any printable ASCII text (characters 32–126) into ASCII art
- Choose from three banner styles: **standard**, **shadow**, and **thinkertoy**
- Download generated ASCII art as `.txt`, `.md` or `csv`
- Clean web UI with static file serving
- Dockerized for easy deployment

## Requirements

- [Go](https://go.dev/) 1.18 or higher
- [Docker](https://www.docker.com/) (optional, for containerized deployment)

## Usage

### Running Locally

```bash
git clone https://github.com/your-username/ascii-art-web.git
cd ascii-art-web
go run .
```

Then open your browser and navigate to:

```
http://localhost:8000
```

### Running with Docker

```bash
# Build the image
docker build -t ascii-art-web .

# Run the container
docker run -d -p 8000:8000 --name ascii-art-web ascii-art-web
```

Then open your browser and navigate to:

```
http://localhost:8000
```

To stop the container:

```bash
docker stop ascii-art-web
```

## HTTP Endpoints

| Method | Path        | Description                              |
|--------|-------------|------------------------------------------|
| GET    | `/`         | Serves the main index page               |
| POST   | `/ascii-art`| Generates and returns ASCII art          |
| GET    | `/about`    | Serves the about page                    |
| GET    | `/statics/` | Serves static assets (CSS, images)       |

## Input Constraints

- Input must consist of printable ASCII characters (Unicode range 32–126)
- Empty input is rejected with a `400 Bad Request` response
- Newlines (`\n`) in input are supported and render as separate lines of ASCII art

## Banner Styles

| Banner      | Description                         |
|-------------|-------------------------------------|
| standard    | Classic block-style ASCII art        |
| shadow      | Characters with a drop shadow effect |
| thinkertoy  | Playful, rounded character style     |

## Authors

- Omafu Samuel & Oduh Emmanuel  