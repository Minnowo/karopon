package cc.headpats.karopon.model

// Tag string helpers, the same rules as the web UI (src/ui/src/utils/tags.ts).

/** Has a namespace: a ':' with something before it. "foo:bar" and "foo:" yes, ":bar" and "foo" no. */
fun hasNamespace(text: String) = text.indexOf(':') > 0

/** Has both a namespace and a name: something on each side of the first ':'. */
fun isValidTag(text: String): Boolean {
    val i = text.indexOf(':')
    return i > 0 && i < text.length - 1
}

/** "foo:bar" -> Tag("foo", "bar"); without a ':' the whole text is the name. */
fun splitTag(text: String): Tag {
    val i = text.indexOf(':')
    return if (i == -1) Tag("", text.trim()) else Tag(text.substring(0, i).trim(), text.substring(i + 1).trim())
}

private val hexColor = Regex("^#([0-9A-Fa-f]{3}|[0-9A-Fa-f]{6})$")
private val cssVarColor = Regex("^--[a-zA-Z][a-zA-Z0-9-]*$")

/** A tag color the web UI accepts: #rgb, #rrggbb, or a CSS variable name like --color-c-pink. */
fun isValidTagColor(value: String) = hexColor.matches(value) || cssVarColor.matches(value)
