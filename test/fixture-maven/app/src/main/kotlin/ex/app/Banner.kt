package ex.app

import ex.util.Helper

// Kotlin is resolved by name and cannot tell the two copies of Helper apart: the reference is left out.
fun banner(): String = Helper.help()
