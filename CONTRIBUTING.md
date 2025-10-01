# Contributing to Zamski Vibe Guard

Thank you for your interest in contributing to Zamski Vibe Guard! This document provides guidelines for contributing to the project.

## Getting Started

1. **Fork the repository** on GitHub
2. **Clone your fork** locally:
   ```bash
   git clone https://github.com/YOUR_USERNAME/vibe-guard.git
   cd vibe-guard
   ```
3. **Install dependencies**:
   ```bash
   go mod download
   ```
4. **Build and test**:
   ```bash
   go build -o zamski-vibe-guard
   ./zamski-vibe-guard demo
   ```

## Development Workflow

1. **Create a branch** for your feature or bugfix:
   ```bash
   git checkout -b feature/your-feature-name
   ```

2. **Make your changes** following the code style guidelines below

3. **Test your changes**:
   ```bash
   # Build
   go build -o zamski-vibe-guard

   # Run demo
   ./zamski-vibe-guard demo

   # Run verify
   ./zamski-vibe-guard verify --goals examples/goals.yml --metrics examples/k6_summary.json
   ```

4. **Commit your changes** with a clear commit message:
   ```bash
   git commit -m "Add feature: description of your changes"
   ```

5. **Push to your fork**:
   ```bash
   git push origin feature/your-feature-name
   ```

6. **Open a Pull Request** on GitHub

## Code Style Guidelines

- Follow standard Go conventions (use `gofmt`)
- Add comments for exported functions and types
- Keep functions focused and single-purpose
- Handle errors explicitly
- Write descriptive variable names

## Adding New Features

### Adding a New Metrics Collector

1. Create `internal/collectors/{tool}/collector.go`
2. Implement the collector pattern:
   ```go
   type Collector struct {
       sourceName string
   }

   func NewCollector(sourceName string) *Collector
   func (c *Collector) CollectFromFile(path string) (map[string]map[string]float64, error)
   ```
3. Add tests
4. Update documentation

### Adding a New Operator

1. Add constant to `internal/models/models.go`
2. Update validation in `internal/config/parser.go`
3. Add comparison logic in `internal/evaluator/engine.go`
4. Add tests
5. Update documentation

## Testing

Before submitting a PR, ensure:

1. The code builds without errors:
   ```bash
   go build -o zamski-vibe-guard
   ```

2. The demo works:
   ```bash
   ./zamski-vibe-guard demo
   ```

3. Verify command works:
   ```bash
   ./zamski-vibe-guard verify --goals examples/goals.yml --metrics examples/k6_summary.json
   ```

4. JSON output is valid:
   ```bash
   ./zamski-vibe-guard verify --goals examples/goals.yml --metrics examples/k6_summary.json --format json | jq
   ```

## Pull Request Guidelines

- **Title**: Clear and descriptive (e.g., "Add Gitleaks collector for security metrics")
- **Description**: Explain what changes you made and why
- **Tests**: Include tests for new functionality
- **Documentation**: Update README.md or CLAUDE.md if needed
- **Single Purpose**: One feature/fix per PR

## Questions?

- Open an issue for discussion
- Check existing issues and PRs for similar work

## License

By contributing, you agree that your contributions will be licensed under the MIT License.
