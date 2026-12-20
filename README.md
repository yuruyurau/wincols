# wincols

A Windows CLI tool that estimates terminal column count from the foreground window's client width.

## Build

```bash
go build -trimpath -ldflags="-s -w" -o wincols.exe
```

## Usage

```bash
# Default character width (11.0px)
wincols.exe

# Custom character width
wincols.exe 13.5
```

Outputs only the number of columns (no trailing newline).

## Example (vifm)

```vim
" Sync columns to current window width
command! FixLayout :execute 'set columns=' . system('wincols')
nnoremap ,r :FixLayout<cr>

" After launching an external tool
command! Sketch :execute '!sketch --watch %"f' | execute 'set columns=' . system('wincols 11.0')
```

## Notes

- Measures the currently focused window (`GetClientRect`, High-DPI aware).
- Assumes a monospaced font. Adjust the character width argument to match your font size.

## License

[MIT](LICENSE)
