# Agent instructions

## Go constants

- Assign explicit values to constants instead of using `iota`.

## MyGo UI styles

- Keep shared MyGo UI styles, compositions, and dimensions in `internal/style`.
- Keep plugin-only styles and dimensions in each plugin directory, such as `internal/plugins/diff/style.go`.
- Use exported shared styles from `internal/style` in business packages.
- Plugins may define local styles for plugin-only windows and views.
- Add shared interface styles to `internal/style/styles.go` first.
- Plugin windows must follow GoDock's light, dark, and system appearance settings, including when the appearance changes while a window is open.
- Use MyGo palette colors or `style.LightDark` for plugin window backgrounds, text, borders, controls, and editor highlights. Use an appearance-aware loading background for WebViews and let their pages respond to `prefers-color-scheme`.

## Internationalization

- Store app and plugin messages in the root MyGo ARB catalogs under `locales`.
- Keep `locales/en.json` as the source catalog.
- Use the generated accessors from the root `locales` package in business code.
- Do not call `Catalog.Say`, `Catalog.Format`, or dynamic message wrappers from business code.
- Do not select messages through reflection, constructed strings, or dynamic catalog keys. Use an explicit generated accessor or a switch over generated accessors.
- Do not edit generated catalog accessors manually.
- Run catalog generation or checks only when explicitly requested.
