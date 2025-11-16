# Tracky - Event tracking CLI tool

## What is Tracky?

Tracky is a command-line interface (CLI) tool designed to help users manage and track various events. Whether it's personal appointments, maintenance tasks, or any recurring activities, Tracky allows you to easily add, remove, update, and list events with simple commands. Track how much time has passed since your last blood donation, medical checkup, or any other recurring event.

## Features

## Supported platforms

Cross-platform: Works on Windows, macOS, and Linux.

## Installation

To install Tracky, follow these steps:

1. Ensure you have Go installed on your system. You can download it from [golang.org](https://golang.org/dl/).
2. Open your terminal.
3. Run the following command to install Tracky:

```bash
go install github.com/nerconer/tracky@latest
```

## Supported commands

```bash
tracky add <event_name> [--date <YYYY-MM-DD>] --description <event_description> # Add a new event occurrence
tracky remove <event_name>                                                      # Remove an event type by name
tracky show                                                                     # List all event types
tracky show <event_name>                                                        # Show details about a specific event type
tracky help                                                                     # Show help information
# TODO: tracky update <event_id> [--date <YYYY-MM-DD>]                          # Update the date of a specific event
# TODO: tracky merge <source_event> <target_event>                              # Merge two event types into the first one
```

## Examples

```bash
# Add a new event occurrence for "haircut" with today's date
tracky add haircut --description "Regular haircut appointment"
# Check how long since the last "haircut" event
tracky show haircut
# List all tracked events
tracky show
```
