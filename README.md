# coverslim

Deduplicate go coverage files.

When executing tests for multiple packages and using `-coverpg` option there can be multiple copies of the same coverage line. This can generate huge coverage files.

Note: only tested with `-covermode=set`.
