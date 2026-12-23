<div align="center">

<img src="logo/readme/header.svg" width="100%" alt="Čeština, a programming language that speaks Czech">

### `nech · pokud · dokud · vypiš`

**Write programs in Czech, diacritics included. From your first greeting to your own game.**

</div>

> [!WARNING]
> This is not a final release. It may contain bugs. You build and run it at your own risk.

## What it can do

<table align="center">
  <tr>
    <td align="center" width="105"><img src="logo/readme/hry.svg" width="56" height="56" alt=""><br><sub><b>Games</b></sub></td>
    <td align="center" width="105"><img src="logo/readme/exe.svg" width="56" height="56" alt=""><br><sub><b>Makes .exe</b></sub></td>
    <td align="center" width="105"><img src="logo/readme/obrazky.svg" width="56" height="56" alt=""><br><sub><b>Images</b></sub></td>
    <td align="center" width="105"><img src="logo/readme/zvuky.svg" width="56" height="56" alt=""><br><sub><b>Sounds</b></sub></td>
    <td align="center" width="105"><img src="logo/readme/soubory.svg" width="56" height="56" alt=""><br><sub><b>Files</b></sub></td>
    <td align="center" width="105"><img src="logo/readme/tridy.svg" width="56" height="56" alt=""><br><sub><b>Classes</b></sub></td>
    <td align="center" width="105"><img src="logo/readme/rychlost.svg" width="56" height="56" alt=""><br><sub><b>Fast</b></sub></td>
  </tr>
</table>

Programs compile straight to machine code. And the compiler? **It is written in Čeština too**, and it compiles itself.

## What it looks like

<p align="center"><img src="logo/readme/kod.svg" width="840" alt="Example: a catch-the-ball game"></p>

This is a complete game: you catch the ball with the mouse and score points.

<details>
<summary><b>A simpler example to copy</b></summary>

```
třída Pes
    funkce vytvoř(jméno)
        toto.jméno = jméno
    konec
    funkce zvuk() vrať $"{toto.jméno} dělá haf!" konec
konec

pro každý kdo v ["Rek", "Ťapka"]
    vypiš Pes(kdo).zvuk()
konec
```

It prints:

```
Rek dělá haf!
Ťapka dělá haf!
```

</details>

## Games written in Čeština

<table align="center">
  <tr>
    <td align="center"><img src="logo/readme/raketa.png" width="400" alt="A rocket shooting asteroids in space"><br><b>Raketa</b></td>
    <td align="center"><img src="logo/readme/had.png" width="380" alt="A snake collecting apples on a grid"><br><b>Had</b></td>
  </tr>
</table>

## Build it

There is no ready-made `.exe`. You build it yourself in a few minutes.

1. Install [Go](https://go.dev/dl) 1.22 or newer.
2. Download this repository with **Code**, then **Download ZIP**, and extract it.
3. Double-click `sestav.bat`. On Linux, run `sh sestav.sh`.

You get `cestina-nova.exe` for 64-bit Windows, and you no longer need Go. The checksum is in [howtobuild.html](howtobuild.html).

## Your first program

Double-click `cestina-nova.exe` and type:

```
vypiš "Ahoj, světe!"
```

Save longer programs in a `.cestina` file and drag it onto `cestina-nova.exe`. To turn one into a standalone `.exe`, type:

```
sestav C:/path/hra.cestina
```

## What is where

| Folder | Contents |
| --- | --- |
| [`prekladac`](prekladac) | the compiler and runtime, written in Čeština |
| [`knihovna`](knihovna) | built-in functions, the graphics window and turtle graphics |
| [`zavadec`](zavadec) | a small Čeština in Go that builds the real one the first time |

## About

Čeština is a project by [JustSlixCZ](https://github.com/JustSlixCZ). The code was written by the AI Claude to my specification. Found a bug or have an idea? Open an issue. If you like the project, leave a star.

Anyone may use, modify and share it under the [MIT](LICENSE) licence.

<img src="logo/readme/paticka.svg" width="100%" alt="">