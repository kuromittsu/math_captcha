# Math Captcha

## Usage

### Flags

| name     | flag         | type   | default  | desc.                         |
| -------- | ------------ | ------ | -------- | ----------------------------- |
| a        | `--a`        | int    | 0        | first number                  |
| b        | `--b`        | int    | 0        | second number                 |
| w        | `--w`        | int    | 0        | render width                  |
| h        | `--h`        | int    | 0        | render height                 |
| out      | `--out`      | string | `base64` | output type `base64` or `png` |
| fontpath | `--fontpath` | string | ""       | path to font `ttf`            |

### Output to Base64

#### Base64 flag

| name | flag    | type   | value    |
| ---- | ------- | ------ | -------- |
| out  | `--out` | string | `base64` |

see more [flags](#flags)

#### Example

```shell
math_captcha.exe --a=2 --b=3 --out=base64
```

will output like this

<pre style="white-space: pre-wrap; word-wrap: break-word;">
iVBORw0KGgoAAAANSUhEUgAAAJYAAAA8CAIAAAAL5NQ9AAAWaElEQVR4nOR8WWxkx3lu/VV11l65D8kmh7OIM5pNu2zPSGNZC2RZhq6Ne68t3wv74iIB4gB5MAIEAfIUv+QlecuGJAhs+CEOEkdWLFmKvEmyZMjyjKzxSDOj2TgL96XJXs9Wp6qCc7rZbJLdZJ8mOZSTb4jB6XNqPV/9Vf//11+Hvvjii6hFSNlqytYBsF0lSSGcYo65jhS8csfxXX/5ek2lRFE0I041HQmJ2Ko0lFBDMaLVrVK0bf2IDNxqwp3gb1uLtXILnl2u8edxrzF/YaXc86zCEmdeQOFq...
</pre>

you can preview using [Base64 viewer](https://base64-viewer.onrender.com/)

![Base64 viewer](./docs/images/base64_viewer.jpg)

### Output to PNG

#### PNG flag

| name | flag    | type   | value |
| ---- | ------- | ------ | ----- |
| out  | `--out` | string | `png` |

see more [flags](#flags)

#### Example

```shell
math_captcha.exe --a=2 --b=3 --out=png
```

will output like this

```txt
successfully generate : math_captcha_2_3.png
```

or preview like this

![math_captcha_2_3.png](./docs/images/math_captcha_2_3.png)

## Task

Using [go-task/task](https://github.com/go-task/task)

### Build

Build to executable `math_captcha.exe` at folder `build`

```shell
task mathb
```

or

```shell
task math_build
```

check [Taskfile.yml](Taskfile.yml)

### Run output base64

Run executable `math_captcha.exe` in folder `build`

```shell
task tbase64
```

or

```shell
task test_base64
```

check [Taskfile.yml](Taskfile.yml)

### Run output PNG

Run executable `math_captcha.exe` in folder `build`

```shell
task tpng
```

or

```shell
task test_png
```

check [Taskfile.yml](Taskfile.yml)

## Build from source

```
go build -o ./build/math_captcha.exe ./cmd/math/
```

## Todo

- [ ] Add more operation (-, x, /)
- [ ] Make magic numbers more customizable
- [ ] Add more outputs (JPG, ...)
