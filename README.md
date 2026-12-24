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

<p align="center"><img src="logo/readme/sroubek.png" width="800" alt="A small robot jumping between platforms in a factory"><br><b>Šroubek</b>, a platformer with a camera, animations and three levels</p>

<table align="center">
  <tr>
    <td align="center"><img src="logo/readme/raketa.png" width="400" alt="A rocket shooting asteroids in space"><br><b>Raketa</b></td>
    <td align="center"><img src="logo/readme/had.png" width="380" alt="A snake collecting apples on a grid"><br><b>Had</b></td>
  </tr>
</table>

## Windows with buttons

<p align="center"><img src="logo/readme/prani.png" width="700" alt="A greeting card maker with text boxes, sliders and a preview"></p>

A button, a text box or a slider is one line each, and it tells you straight away what the user did:

```
jméno = o.políčko(20, 20, 200, jméno)
pokud o.tlačítko(20, 80, 120, 40, "Pozdrav") pak
    pozdrav = $"Ahoj, {jméno}!"
konec
```

## Speed: 2.3 and 3.0

The same programs in both versions, on the same machine, in milliseconds. Lower is better.

| Task | 2.3 | 3.0 | Faster |
|---|---|---|---|
| sorting 200 thousand numbers | 215 | **6** | 36× |
| 1 million method calls, bouncing balls | 439 | **15** | 29× |
| 5 million decimal divisions | 169 | **13** | 13× |
| 20 million loop rounds | 105 | **33** | 3.2× |
| 500 thousand dictionary writes | 147 | **49** | 3× |
| prime sieve up to 2 million | 79 | **29** | 2.7× |
| fib(32) | 27 | **13** | 2.1× |

Your own programs may gain more or less, depending on what they do.

## Changelog

### 3.0
- **Faster objects:** methods that only calculate with decimal properties run about 1.8× faster than in 2.8. It pays off most when `vytvoř` sets them to decimal numbers (`toto.x = 0.0`, not `0`).

### 2.8
- **Optional types** for variables, parameters and results. Leave them out wherever you like, old programs work without changes.

```
funkce vzdálenost(x: desetinné, y: desetinné): desetinné
    vrať odmocnina(x * x + y * y)
konec

nech životy: celé = 3
nech cíl: Bod? = nic
```

- The types are `celé`, `desetinné`, `číslo`, `text`, `seznam`, `slovník`, `pravdivost`, `funkce`, `objekt`, or the name of your class. A question mark also allows `nic`.
- Types catch mistakes: `životy = "tři"` stops with `proměnná 'životy' má být celé číslo, ale je to text`.
- `celé` holds numbers up to about 4.6 quintillion. Leave the type out if you need bigger ones.
- **A smarter compiler** that works out many types on its own and puts small functions straight into the code that calls them.

### 2.7
- Faster loops, function calls and objects.
- Faster sorting of numbers.

### 2.6
- Decimal numbers no longer need memory for every step.
- Faster lists, dictionaries, objects and drawing.

### 2.5
- **Your own icon:** `ikona("game.png")` sets it for the window and the finished `.exe`.
- **Full screen:** `o.celá_obrazovka()` scales the whole game, your coordinates stay the same.
- **Animations** from a sprite sheet or a list of pictures.
- **A camera** that follows the player, stays inside the level and can shake.
- **Transitions** between scenes, and values that change smoothly on their own.

### 2.4
- Buttons, text boxes, sliders, checkboxes and choices for your own windows.
- Images and sounds go inside the `.exe`, so you only share one file.
- Mistakes come with advice: `neznám jméno 'počte' (nemyslel jsi 'počet'?)`.

### 2.3
- The previous version in this repository.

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
