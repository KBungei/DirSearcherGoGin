# Dir Path Searcher

This project is a directory path searcher web application built with Go and the Gin framework. It allows users to add root directory paths, watch them for changes, scan subdirectories, and perform advanced searches on the directory paths.

## Features

- Add root directory paths to watch and scan
- Real-time directory watching and scanning
- Search paths with advanced query syntax (e.g., tree search, exclude)
- Simple web frontend for interaction

## Installation

1. Ensure you have Go 1.20 or later installed.
2. Clone the repository:
   ```
   git clone https://github.com/KBungei/DirSearcherGoGin.git
   cd DirSearcherGoGin
   ```
3. Download dependencies:
   ```
   go mod download
   ```
4. Build the application:
   ```
   go build -o dirpathsearcher.exe
   ```
5. Run the application:
   ```
   ./dirpathsearcher.exe
   ```
6. Open your browser and navigate to `http://localhost:8080` to use the app.

## Usage

- Use the web interface to add root directory paths you want to watch and search.
- The app will scan and watch these directories asynchronously.
- Use the search input to find paths with support for tree search (`>`) and exclude (`!`) operators.
- Copy search results easily with the provided button.

## Development

- The backend is written in Go using the Gin framework.
- Frontend files are located in the `static` directory.
- Database used is SQLite (`dirpaths.db`).

## License

This project is open source and available under the MIT License.
