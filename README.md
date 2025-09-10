# perfstats
It's a simple tool that perform analysis of server or linux machine performance stats through the terminal.
`perfstat` was implemented using _Bash Script_ and _Golang_ as main languages to achieve the purpose.

# Features
You would be able to see:
- Total CPU usage
- Total Memory usage
- Total Disk usage
- Top 5 processes by CPU usage
- Top 5 processes by Memory usage

It's an initial project, with the possibility of adding more features in the future, who knows.

# Usage
## Clone repository
First of all, clone the repository:
```bash 
git clone https://github.com/sineto/perfstats.git

## and then access the cloned project
cd perfstats
```
## Golang binary
You can see the list of command just running the binary file. Let's see a overview of it:
```bash
perfstats - CLI to process server performance stats

Usage:
    perfstats [command]

Available Commands:
  cpu         CPU stats
  disk        Disk stats
  help        Help about any command
  mem         Memory stats
  proc        show top 5 processes list - use --sort=(cpu|mem) to sort processes

    Flags:
-h, --help   help for perfstats

Use "perfstats [command] --help" for more information about a command.
```

So, justo do it:
```bash
./perfstats [command]
```

## Bash Script
You have two ways to perform that:
1. Just running the bash command followed by the name of `.sh` file:
```bash
bash perfstats.sh
```
or

2. You can grant execute permission to the file, and then run as a binary file:
```bash
## grant exec permission
chmod +x perfstats.sh

## and then just do it:
./perfstats.sh
```
# Important things
- I do not pretend port this project to be compatible with MacOS and Windows.

# Reference
https://roadmap.sh/projects/server-stats