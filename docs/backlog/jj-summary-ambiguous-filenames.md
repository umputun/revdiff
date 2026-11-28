---
worth: maybe
where: app/diff/jj.go:parseSummary
added: 2026-11-28
---
# jj summary parsing misreads filenames containing ` => `, braces or newlines

`(*Jj).ChangedFiles` reads `jj diff --summary`, which prints paths unescaped. A file literally named
`a => b.txt` renamed to `r => s.txt` comes out as `R {a => b.txt => r => s.txt}`, a name with braces
collides with the `{old => new}` rename form, and a newline splits one entry across lines. The parser
then shows wrong paths or wrong pairs. Every ordinary output measured on jj 0.47.1 parses correctly;
only such filenames are affected.

A path-safe listing exists, measured on jj 0.47.1, and honors `--from`/`--to` and path filters:

```
jj diff -T 'status ++ "\0" ++ source.path().display() ++ "\0" ++ target.path().display() ++ "\0"'
```

Each file is three NUL-terminated fields: `modified|added|removed|copied|renamed`, source path,
target path. Use the `status` keyword, not `status()`; `.display()` is cwd-relative like `--summary`.
`jj diff -T` arrived in jj 0.31.0 (changelog), above revdiff's 0.27 floor, so shipping it is a design
call still to make:

- raise the documented jj floor to 0.31 and drop the brace parsing (`expandRename`, `joinRenamePath`,
  the three summary regexes); users on 0.27 to 0.30 lose the file list;
- or use the template on 0.31+ and keep `--summary` for older jj behind a version check, which means
  two parsers.

`jj diff --git` headers and `--name-only` are no alternative: neither quotes special paths, and
`--name-only` drops rename sources. `jj file list` in `app/diff/directory.go` has the same newline
ambiguity, and accepts `-T` since jj 0.26 per the changelog (not measured), inside the current floor.
