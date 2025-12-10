---
name: project.instructions.md
description: Project instructions for a development services manager application.
applyTo: "**"
---

# Project

A project to run multiple development services easily from a config file.

## Goal

- Provide a simple yml file with config (see yml.go), it's show how to define a services list for a project
- Launch all services from the config file
- Show a TUI (terminal user interface) to monitor services status and logs & control them (start/stop/restart)
- Handle proper shutdown of all services on exit
- Use Bubble Tea for TUI (https://github.com/charmbracelet/bubbletea)
- Use Go for concurrency and process management
- Build a single binary for easy distribution
- Support hot-reload of config file (optional)
- Provide keyboard shortcuts for navigation and control
- Log output for each service, with option to view logs in TUI, each service is a separate process, and a separate log file and a separate log view in TUI
  - Log files will be stored in the same directory as configured in the `cwd` field of each service
- Allow filtering services in TUI (e.g. show only running services)
- Handle errors and display error status in TUI
- Allow individual service restart from TUI
- Allow filtering services in TUI (e.g. show only running services)
- Support for environment variables in config file (optional)

### Exemple of a config.yml I want to used for a projet

```yaml
.SPRING_ENVS: &spring_envs
  env:
    SPRING_PROFILES_ACTIVE: "local"
    SPRING_OUTPUT_ANSI_ENABLED: "ALWAYS"
  DEV_DIR: "D:/Dev"

name: "Dev ES-1452 (jira ticket)"
apps:
  - name: "api-gw"
    <<: *spring_envs
    command: "mvn clean compile spring-boot:run"
    cwd: "$DEV_DIR/api-gw-internal"
  - name: "auth-service"
    command: "mvn clean compile spring-boot:run"
    cwd: "$DEV_DIR/auth-service"
  - name: "front-mono-repo"
    command: "bunx nx run serve:auth-app:development"
    cwd: "$DEV_DIR/front-mono-repo"
```

## Tech Stack

- Go for the main application
- Bubble Tea for TUI
- YAML for configuration file
