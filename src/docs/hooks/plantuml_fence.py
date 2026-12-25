import re
import zlib

SERVER = "https://www.plantuml.com/plantuml/svg/"

FENCE_RE = re.compile(
    r"^[ \t]*```(?:puml|plantuml)[ \t]*\r?\n(?P<body>.*?)^[ \t]*```[ \t]*$",
    re.DOTALL | re.MULTILINE | re.IGNORECASE,
)


def _encode6bit(b):
    if b < 10:
        return chr(48 + b)
    b -= 10
    if b < 26:
        return chr(65 + b)
    b -= 26
    if b < 26:
        return chr(97 + b)
    b -= 26
    if b == 0:
        return "-"
    if b == 1:
        return "_"
    return "?"


def _append3bytes(b1, b2, b3):
    c1 = b1 >> 2
    c2 = ((b1 & 0x3) << 4) | (b2 >> 4)
    c3 = ((b2 & 0xF) << 2) | (b3 >> 6)
    c4 = b3 & 0x3F
    return (
        _encode6bit(c1 & 0x3F)
        + _encode6bit(c2 & 0x3F)
        + _encode6bit(c3 & 0x3F)
        + _encode6bit(c4 & 0x3F)
    )


def _encode64(data):
    out = []
    for i in range(0, len(data), 3):
        chunk = data[i:i + 3]
        if len(chunk) == 3:
            out.append(_append3bytes(chunk[0], chunk[1], chunk[2]))
        elif len(chunk) == 2:
            out.append(_append3bytes(chunk[0], chunk[1], 0)[:3])
        else:
            out.append(_append3bytes(chunk[0], 0, 0)[:2])
    return "".join(out)


def _deflate(text):
    compressor = zlib.compressobj(9, zlib.DEFLATED, -15)
    return compressor.compress(text.encode("utf-8")) + compressor.flush()


def _diagram_url(source):
    return SERVER + _encode64(_deflate(source))


def on_page_markdown(markdown, **kwargs):
    def replace(match):
        source = match.group("body").strip("\r\n")
        if "@startuml" not in source:
            source = "@startuml\n" + source + "\n@enduml"
        url = _diagram_url(source)
        return '\n\n<p><img alt="PlantUML diagram" src="{0}"></p>\n\n'.format(url)

    return FENCE_RE.sub(replace, markdown)