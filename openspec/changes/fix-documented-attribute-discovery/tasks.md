# Tasks

## 1. Documented attribute names

- [x] 1.1 Test the generator's name filter and the CLI warnings and preserved values for `nslimit`, `nslimit1` and a custom attribute. Reproduce the missing name and warning before the fix.
- [x] 1.2 Accept digits after the first character and regenerate the catalog. Check that only `nslimit1` is added for graphs and that the generator and CLI tests pass.

## 2. Integration

- [x] 2.1 Run `make lint test provenance` and compare `-Tcanon` stdout and stderr before and after the fix. Verify unchanged stdout and one additional warning.
