## WC clone that counts lines, words, bytes and runes from files or stdin.

| Stage | Feature        | Concepts                    |
| ----- | -------------- | --------------------------- |
| 1     | Count bytes    | `io.Reader`, `Read`         |
| 2     | Count lines    | Newline, `\n`               |
| 1     | Count words    | `unicode.IsSpace`           |
| 1     | Count runes    | UTF-8, `utf8`               |
| 1     | Read files     | `os.Open`, `defer`          |
| 1     | Read stdin     | `os.Stdin`                  |
| 1     | CLI flags      | `flag package`              |
| 1     | Multiple files | Aggregation, error handling |
