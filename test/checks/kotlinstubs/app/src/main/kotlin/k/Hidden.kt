package k
class HC(i: Int) { @Deprecated("x", level = DeprecationLevel.HIDDEN) constructor(s: String?) : this(1)
    constructor(s: List<Int>?) : this(2)
    @Deprecated("x", level = DeprecationLevel.HIDDEN) @JvmField val jf = 1
    @Deprecated("x", level = DeprecationLevel.HIDDEN) lateinit var li: String
    @Deprecated("x", level = DeprecationLevel.HIDDEN) var hp = 1
    companion object { @Deprecated("x", level = DeprecationLevel.HIDDEN) const val HK = 1
        @Deprecated("x", level = DeprecationLevel.HIDDEN) @JvmField val hf = "a"
        @Deprecated("x", level = DeprecationLevel.HIDDEN) @JvmStatic fun hs() = 1
        @JvmSynthetic @JvmField val sf = "a" } }
object HO { @Deprecated("x", level = DeprecationLevel.HIDDEN) const val K = 1
    @Deprecated("x", level = DeprecationLevel.HIDDEN) lateinit var li: String }
@Deprecated("x", level = DeprecationLevel.HIDDEN) const val HTK = 1
interface HI { @Deprecated("x", level = DeprecationLevel.HIDDEN) var hp: Int
    @Deprecated("x", level = DeprecationLevel.HIDDEN) fun hf(): Int
    @get:Deprecated("x", level = DeprecationLevel.HIDDEN) val hg: Int }
class HID(i: HI) : HI by i
