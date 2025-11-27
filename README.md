# Caching Proxy

A simple caching proxy server written in Go.

## Features

- Caches responses from upstream servers.
- Reduces latency for repeated requests.
- Easy to run and configure.

## Getting Started

### Prerequisites

- [Go](https://golang.org/doc/install) installed on your machine.

### Running the proxy

1.  **Clone the repository:**
    ```sh
    git clone https://github.com/saifeddineelhanoune/Caching-proxy.git
    cd Caching-proxy
    ```

2.  **Run the server:**
    ```sh
    go run main.go
    ```
    The proxy server will start on the default port.

## Usage

Once the proxy server is running, you can configure your client to use it. For example, using `curl`:

```sh
curl -x http://localhost:8080 http://example.com
```

## Project link
https://roadmap.sh/projects/caching-server