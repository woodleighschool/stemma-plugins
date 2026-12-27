# Stemma Plugins

[Stemma](https://github.com/woodleighschool/stemma) plugins for finding vendor installers and
packaging the Fleet agent for macOS.

| Plugin                         | Operations                                                                 |
| ------------------------------ | -------------------------------------------------------------------------- |
| [Downloads](docs/downloads.md) | Resolve Blackmagic, Cricut, Epson, Microsoft, Python and Unity installers. |
| [Fleetd](docs/fleetd.md)       | Resolve Fleet components and build a macOS installation payload.           |

## 🧩 Catalogs

Both plugins require Stemma's resolver interface 4. Fleetd also uses resource interface 4.
Run `stemma plugins inspect --verify` to check the installed CLI against the selected plugins.

Add the plugins you use to `spec.plugins` in `stemma.yaml`. Replace `VERSION` with a
[release number](https://github.com/woodleighschool/stemma-plugins/releases) without the leading `v`.

```yaml
spec:
  plugins:
    downloads:
      image: ghcr.io/woodleighschool/stemma-plugins/downloads:VERSION
    fleetd:
      image: ghcr.io/woodleighschool/stemma-plugins/fleetd:VERSION
```

Run `stemma plugins update` and review the lock changes. You can also pin the OCI index digest
directly in the image reference. Stemma executes the plugin for your platform during validation.

## 🧑‍💻 Development

```sh
mise install
mise run build
mise run test
mise run lint
```

To test a local build, replace the plugin's `image` with `path` pointing to the built directory.
For example, a catalog beside this checkout can use `path: ../stemma-plugins/build/downloads`.
Run `stemma plugins update downloads` after each rebuild.

## 📦 Releases

Each release publishes a separate OCI index for each plugin. The bundles contain a native
executable and licence notices for macOS, Linux and Windows on amd64 and arm64.
