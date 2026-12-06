## Summary

<!-- Describe what this PR changes and why. -->

## Related Issue

Closes #

## Type of Change

- [ ] Bug fix (`fix`)
- [ ] New feature / rule (`feat`)
- [ ] Refactor / performance (`refactor` / `perf`)
- [ ] Tests / docs (`test` / `docs`)

## Verification Checklist

- [ ] `go vet ./...` passes
- [ ] `go test -v -race ./...` passes
- [ ] Table-driven unit tests added or updated (including false-positive cases where applicable)
- [ ] Worker remains entity-agnostic (preserves original `type` on callback)
