# Agent instructions

## Style directory conventions

- Keep all MyGo UI style attributes, style compositions, and interface dimensions in `internal/style`.
- Business packages should use exported styles from `internal/style` instead of defining style variables in window, plugin, or platform files.
- Add new interface styles to `internal/style/styles.go` first.

## Internationalization conventions

- Store app messages in MyGo ARB catalogs under `locales`.
- Keep `locales/en.json` as the source catalog and run `go tool mygo generate .` after changing messages.
- Store plugin-specific catalogs under the plugin directory, such as `internal/plugins/launcher/locales`.
- Plugin catalogs use a library catalog and keep their own source and translated messages close to the plugin implementation.
- Run `go tool mygo i18n check -generated .` before committing catalog or generated-code changes.
