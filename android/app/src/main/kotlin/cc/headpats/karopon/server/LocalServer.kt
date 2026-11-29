package cc.headpats.karopon.server

import android.util.Log
import java.util.concurrent.Executors

private const val TAG = "LocalServer"

const val LOCAL_SERVER_PORT = 9070
const val LOCAL_SERVER_URL = "http://127.0.0.1:$LOCAL_SERVER_PORT/"

/**
 * Runs the embedded Go server on a background thread, restarting it if it dies.
 * start() and stop() return immediately and are applied in call order.
 */
object LocalServer {

    private class Run(onReady: (() -> Unit)?) {
        @Volatile var alive = true

        // Set while the Go server is up, so a later start() can report it at once.
        @Volatile var ready = false

        @Volatile var onReady: (() -> Unit)? = onReady
    }

    private val executor = Executors.newSingleThreadExecutor()

    // Guards nativeStart against a concurrent nativeStop.
    private val nativeLock = Any()

    // Only touched on the executor thread.
    private var current: Run? = null

    /**
     * onReady is called on a background thread each time the server comes up, and right away if
     * it is already up (a recreated activity needs it to load the page). The newest non-null
     * onReady replaces the previous one; null keeps it.
     */
    fun start(dataDir: String, port: Int, sessionSecret: String, onReady: (() -> Unit)?) {
        executor.execute {
            val running = current
            if (running != null) {
                if (onReady != null) {
                    running.onReady = onReady
                    // May also be called by serve() if the server came up just now; a repeat is harmless.
                    if (running.ready) {
                        onReady()
                    }
                }
                return@execute
            }

            val run = Run(onReady)
            current = run
            Thread { serve(run, dataDir, port, sessionSecret) }.start()
        }
    }

    fun stop() {
        executor.execute {
            val run = current ?: return@execute
            current = null

            synchronized(nativeLock) {
                run.alive = false
                GoServer.nativeStop()
            }
        }
    }

    private fun serve(run: Run, dataDir: String, port: Int, sessionSecret: String) {
        while (true) {
            val code = synchronized(nativeLock) {
                if (!run.alive) {
                    return
                }
                GoServer.nativeStart(dataDir, port, sessionSecret)
            }

            if (code != 0) {
                Log.e(TAG, "go server failed to start, code=$code")
                executor.execute {
                    if (current === run) {
                        current = null
                    }
                }
                return
            }

            run.ready = true
            run.onReady?.invoke()
            GoServer.nativeWaitStopped()
            run.ready = false

            if (run.alive) {
                Log.w(TAG, "go server stopped unexpectedly, restarting")
            }
        }
    }
}
