# Troubleshooting

## Common Issues

### Server Won't Start

#### "no packs found"

```
FATAL: no packs found in directory
```

**Solution:**
1. Check `FYNX_PACKS_DIR` points to correct directory
2. Ensure packs are compiled (`.json` files exist)
3. Compile packs: `make packs`

```bash
ls -la packs/
# Should see: spam.json, spam.sig, etc.
```

#### "address already in use"

```
FATAL: listen tcp :8080: bind: address already in use
```

**Solution:**
1. Find process using port: `lsof -i :8080`
2. Kill process: `kill -9 <PID>`
3. Or use different port: `PORT=8081 ./bin/fynx-server`

#### "invalid pack signature"

```
ERROR: pack signature verification failed: spam
```

**Solution:**
1. Ensure `FYNX_PUBLIC_KEY` matches the key used to sign packs
2. Re-compile packs with correct private key
3. Or disable verification (dev only): unset `FYNX_PUBLIC_KEY`

### Classification Issues

#### No Labels Returned

```json
{"labels": [], "evidence": []}
```

**Causes:**
1. Text doesn't match any rules
2. Wrong packs loaded
3. Case sensitivity issues

**Debug:**
```bash
# Check loaded packs
curl http://localhost:8080/v1/packs

# Test with known matching text
curl -X POST http://localhost:8080/v1/classify \
  -d '{"text": "Buy now! 50% discount!", "include_matched_text": true}'
```

#### Unexpected Matches

**Debug:**
1. Check rule patterns in pack source
2. Test regex patterns: https://regex101.com (use Golang flavor)
3. Inspect pack: `./bin/fynx pack inspect packs/spam.json`

#### Wrong Severity

Severity is aggregated - highest wins per path:

```
Rule A: spam.promotional, severity: low
Rule B: spam.promotional, severity: high
Result: spam.promotional, severity: high
```

### Authentication Issues

#### "missing API key"

```json
{"code": "UNAUTHORIZED", "error": "missing API key"}
```

**Solution:**
```bash
# Add API key header
curl -H "X-API-Key: your-key" http://localhost:8080/v1/classify

# Or disable auth (dev only)
FYNX_AUTH_REQUIRED=false ./bin/fynx-server
```

#### "invalid API key"

```json
{"code": "UNAUTHORIZED", "error": "invalid API key"}
```

**Solution:**
1. Check key is in `FYNX_AUTH_TOKENS` list
2. Check for extra whitespace in key
3. Regenerate key if needed

### Rate Limiting

#### "rate limit exceeded"

```json
{"code": "RATE_LIMITED", "error": "rate limit exceeded"}
```

**Solution:**
1. Wait for rate limit reset (check `X-RateLimit-Reset` header)
2. Upgrade API key tier
3. Use batch endpoint for multiple texts
4. Increase limit: `FYNX_RATE_LIMIT=1000`

### Performance Issues

#### High Latency

**Causes:**
1. Complex regex patterns
2. Many rules per pack
3. Large text input
4. Resource constraints

**Solutions:**
1. Profile with: `FYNX_PPROF_ENABLED=true`
2. Simplify regex patterns
3. Use keyword matchers when possible
4. Limit text size
5. Add more replicas

#### High Memory Usage

**Causes:**
1. Many packs loaded
2. Large regex patterns
3. Memory leak (rare)

**Solutions:**
1. Reduce loaded packs
2. Set memory limits in container
3. Check for memory leaks: `/debug/pprof/heap`

### Build Issues

#### "module not found"

```
go: module github.com/fynx-ai/fynx: not found
```

**Solution:**
```bash
go mod download
go mod tidy
```

#### "undefined: ..."

**Solution:**
```bash
# Ensure Go version matches go.mod
go version
# Should be >= 1.21

# Clean and rebuild
go clean -cache
go build ./...
```

### Docker Issues

#### Container Exits Immediately

**Debug:**
```bash
docker logs fynx
```

**Common causes:**
1. Missing packs directory
2. Invalid environment variables
3. Port already in use

#### Can't Access Container

**Solution:**
```bash
# Check container is running
docker ps

# Check logs
docker logs -f fynx

# Access shell
docker exec -it fynx sh
```

### Pack Compilation Issues

#### "invalid regex"

```
ERROR: invalid regex pattern in rule spam-001: ...
```

**Solution:**
1. Check regex syntax (RE2 flavor)
2. Use https://regex101.com with Golang
3. Avoid backreferences and lookaheads

#### "duplicate rule id"

```
ERROR: duplicate rule ID: spam-001
```

**Solution:**
Ensure all rule IDs are unique within a pack.

#### "invalid severity"

```
ERROR: invalid severity level: medium-high
```

**Valid values:** `info`, `low`, `medium`, `high`, `critical`

## Debug Mode

Enable verbose logging:

```bash
FYNX_LOG_LEVEL=debug ./bin/fynx-server
```

This logs:
- All incoming requests
- Pack loading details
- Rule matching (without text content)
- Timing information

## Health Checks

### Check Server Health

```bash
curl http://localhost:8080/health
# {"status":"ok"}

curl http://localhost:8080/readyz
# {"status":"ok","packs_loaded":3}
```

### Check Loaded Packs

```bash
curl http://localhost:8080/v1/packs
```

### Check Version

```bash
curl http://localhost:8080/version
```

## Getting Help

1. **Documentation:** https://docs.fynx.ai
2. **GitHub Issues:** https://github.com/fynx-ai/fynx/issues
3. **Discord:** https://discord.gg/fynx
4. **Email:** support@fynx.ai

When reporting issues, include:
- Fynx version: `./bin/fynx version`
- Go version: `go version`
- OS/Platform
- Relevant logs (with sensitive data removed)
- Steps to reproduce
