package com.example.notify

enum class Channel(val label: String) {
    EMAIL("e-mail"),
    SMS("text message");

    fun describe(): String = "via $label"

    // An overload: by name, a call links to the first describe (FR-061); compiled classes tell (FR-070).
    fun describe(prefix: String): String = "$prefix $label"

    // Both overloads in one function: by name both calls link to the first one.
    fun both(): String = describe() + describe("both")

    companion object {
        fun default(): Channel = EMAIL

        fun announce(channel: Channel): String = channel.describe("sent")
    }
}

fun Channel.isInstant(): Boolean = this == Channel.SMS

// An extension that calls a member of its receiver: the receiver type counts for the body.
fun Channel.loud(): String = this.label.uppercase()
