# AIOS Repository Instructions

Keep the product and learning systems separate:

- `product/` must build and test without `learning/`.
- `product/` must never import from `learning/`.
- `learning/` may interact with AIOS through public Go APIs, CLI commands,
  HTTP APIs, Kubernetes APIs, or released deployment artifacts.
- Keep changes small and testable; add directories only when a real feature
  needs them.

The AIOS orchestration contract is a private local document. Do not commit it or
make public builds depend on it.
