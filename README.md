# AIOS

AIOS is a learning-first project for understanding Kubernetes deeply while
building an independently shippable infrastructure product.

The repository starts with two intentionally small boundaries:

- `product/` contains the AIOS product and is independently buildable.
- `learning/` contains curriculum and labs and may use the product only through
  documented interfaces.

## Prerequisites

- Go 1.27 or newer within the 1.27 release line
- GNU Make
- Docker
- kubectl
- kind

## First commands

```sh
make test
make build
./bin/aiosctl version
```

The product Go module is published from
`github.com/ammarbajwa/AIOS/product`.
