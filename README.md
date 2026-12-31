# Loglady
This is a small command line tool for colorizing logs, written in Go. It can take input from stdin and has
a TUI implemented using [bubbletea](https://github.com/charmbracelet/bubbletea) and [vanitea](https://github.com/argotnaut/vanitea).
It can be built for multiple platforms using Go and installs with completions in one simple command.

<img width="1080" height="422" alt="loglady-demo" src="https://github.com/user-attachments/assets/b5dfe212-8959-410a-9ad8-bc60fcb7e2b2" />


# Install
Clone the repo and enter the directory
```bash
git clone https://github.com/argotnaut/loglady.git
cd loglady
```
Build for your platform using Go
```bash
go build .
```
Install the binary and its completions using the built-in command
```bash
./loglady --install
```
Run the version command to check everything is working
```bash
loglady -v
```


# Usage
Loglady's main function is colorize logs according to a given set of rules. The logs to be colorized
should be provided through stdin by piping them to the `loglady` command. The rules for colorization
can be provided in a shorthand string using the `--rules` flag (for shorter lists of rules) or in the
form of a rules file name through the `--rules-file` flag (for longer lists of rules).

The rules for colorization follow a certain syntax. Here's an example of a rules file for colorizing
some forestry-related test logs:
```json
[
  { "Height": "-?\\d+\\.\\d+\\sm -> fg:#99CC99" },
  { "Pine": "Pinus => fg:#222222 bg:#AAAA00 u:true" },
  {
    "name": "datetime",
    "rule": "\\[\\d{4}-\\d{2}-\\d{2}\\s*\\d{2}:\\d{2}:\\d{2}\\]",
    "style": {
      "foregroundColor": "#FF5bAA",
      "bold": false,
      "underline": true,
      "strikeThrough": false,
      "italic": true,
      "faint": false
    },
    "styleEntireLine": false,
    "enabled": true
  },
  {
    "name": "coordinates",
    "rule": "Latitude:\\s-?\\d+\\.\\d+,\\sLongitude:\\s-?\\d+\\.\\d+",
    "style": {
      "foregroundColor": "#CC5b55",
      "bold": true
    },
    "styleEntireLine": false,
    "enabled": true
  }
]
```
The shortand is read as follows:
```
<rule> <arrow> <style>
```
where `<rule>` is a string or regex describing which strings should have this rule applied,
`<arrow>` is either `->` or `=>` for applying the rule to the matched string or the whole line,
respectively, and `<style>` is a shorthand string describing how to style the matched text.
(more info on style shorthand can be found [here](https://github.com/argotnaut/loglady/blob/cd31bace17be7a477ceff2fa93ace7eb08c6eea1/cmd/color/types/style.go#L92))

An example using the above rules for the following test logs:
```
[2026-06-14 12:38:05] Latitude: -49.7669, Longitude: 64.6835 | Place: Fir Summit | Height: 1.01 m | Species: Betula pendula
[2026-06-11 23:36:05] Latitude: -11.8008, Longitude: 139.7079 | Place: Birchwood | Height: 3.03 m | Species: Juniperus communis
[2026-06-12 21:30:05] Latitude: -89.5908, Longitude: -158.1005 | Place: Spruce Grove | Height: 0.31 m | Species: Cedrus deodara
[2026-06-14 11:19:05] Latitude: -36.1700, Longitude: 48.1147 | Place: Maple Ridge | Height: 4.92 m | Species: Larix laricina
[2026-06-08 16:07:05] Latitude: 20.8333, Longitude: 72.9190 | Place: Pine Hills | Height: 2.66 m | Species: Pinus ponderosa
[2026-06-11 16:29:05] Latitude: 84.4089, Longitude: 92.1418 | Place: Pine Hills | Height: 2.59 m | Species: Cedrus deodara
[2026-06-09 12:50:05] Latitude: -82.6117, Longitude: 76.1851 | Place: Birchwood | Height: 0.48 m | Species: Larix laricina
[2026-06-08 22:13:05] Latitude: 44.0602, Longitude: -116.4718 | Place: Birchwood | Height: 1.77 m | Species: Picea abies
[2026-06-08 08:06:05] Latitude: -11.9738, Longitude: 32.1576 | Place: Spruce Grove | Height: 4.48 m | Species: Betula pendula
[2026-06-08 03:47:05] Latitude: 8.0896, Longitude: -91.9284 | Place: Appalachian | Height: 1.01 m | Species: Betula pendula
[2026-06-11 21:08:05] Latitude: -28.2039, Longitude: -87.8225 | Place: Maple Ridge | Height: 0.10 m | Species: Juniperus communis
[2026-06-07 19:27:05] Latitude: -16.7907, Longitude: 92.0547 | Place: Appalachian | Height: 2.38 m | Species: Betula pendula
[2026-06-14 04:22:05] Latitude: 44.3328, Longitude: 52.0140 | Place: Spruce Grove | Height: 2.22 m | Species: Cedrus deodara
[2026-06-12 09:05:05] Latitude: -88.0855, Longitude: -0.8433 | Place: Tongue River | Height: 0.56 m | Species: Acer saccharum
```
would look like this:
```bash
cat testlog.log | loglady color --rules-file test-rules.json
```

An example of applying shorthand rules, if the user was trying to highlight lines in red
that mentioned red cedar, would be the following:
```bash
cat testlog.log | loglady color --rules "Thuja plicata => bg:#FF0000"
```
This shorthand allows for additional styling such as bold and strikethrough
