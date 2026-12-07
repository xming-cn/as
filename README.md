## As

A lightweight AWS role switcher written in Go. 

### Install

#### Option 1: Download

Download the latest binary from [Releases](https://github.com/xming-cn/as/releases) and add it to your PATH.

#### Option 2: Go Install

```bash
go install github.com/xming-cn/as@latest
```

Requires Go 1.27+ installed and GOBIN (or GOPATH/bin) in your PATH.

### Configuration

Create `~/.aws/as` and define each role under its own `[<role_alias>]` section:

```ini
[role1_alias]
role1_alias = <ROLE1_ARN>
duration = 8h

[role2_alias]
role2_alias = <ROLE2_ARN>
# default duration is 1h

[administrator]
arn = arn:aws:iam::<ACCOUNT_ID>:role/<ROLE_NAME>
```

### Usage

```
as              # Interactive mode
as console      # Generate AWS Console login URL
as aksk         # Display temporary credentials
as assume       # Update the "as" profile in ~/.aws/credentials
as help         # Show help
```
