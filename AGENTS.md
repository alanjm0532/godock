# Agent instructions

## Style directory conventions

- Keep shared MyGo UI style attributes, style compositions, and interface dimensions in `internal/style`.
- Plugin-specific styles and dimensions belong in the plugin's own directory, such as `internal/plugins/diff/style.go`.
- Business packages should use exported shared styles from `internal/style`; plugin packages may use their local styles for plugin-only windows and views.
- Add new shared interface styles to `internal/style/styles.go` first.

## Internationalization conventions

- Store app messages in MyGo ARB catalogs under `locales`.
- Keep `locales/en.json` as the source catalog and run `go tool mygo generate .` after changing messages.
- Store plugin-specific catalogs under the plugin directory, such as `internal/plugins/launcher/locales`.
- Plugin catalogs use a library catalog and keep their own source and translated messages close to the plugin implementation.
- Run `go tool mygo i18n check -generated .` before committing catalog or generated-code changes.
