package com.example.vpn

import android.app.PendingIntent
import android.content.Intent
import android.net.VpnService
import android.os.Build
import android.os.Handler
import android.os.HandlerThread
import android.os.IBinder
import android.util.Log
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat

/**
 * Native Android VPNService entry point.
 *
 * The system binds this service when the user grants the VPN permission.
 * It owns the VPN interface lifecycle. The actual packet tunnel is handed off
 * to the Go networking engine (integrated via the bind layer); this service
 * manages the Android-facing VPN interface and foreground notification.
 */
class WarpVpnService : VpnService() {

    private companion object {
        const val TAG = "WarpVpnService"
        const val NOTIFICATION_ID = 1
        const val CHANNEL_ID = "warp_vpn_channel"
    }

    private var tunnelThread: HandlerThread? = null
    private var tunnelHandler: Handler? = null

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        Log.i(TAG, "onStartCommand")
        startForeground(NOTIFICATION_ID, buildNotification())
        return android.app.Service.START_STICKY
    }

    override fun onBind(intent: Intent): IBinder? = null

    /** Called by the system when the user revokes the VPN permission. */
    override fun onRevoke() {
        Log.i(TAG, "onRevoke")
        stopTunnel()
        stopSelf()
    }

    override fun onDestroy() {
        super.onDestroy()
        stopTunnel()
    }

    private fun startTunnel() {
        stopTunnel()
        tunnelThread = HandlerThread("WarpVpn-tunnel").apply { start() }
        tunnelHandler = Handler(tunnelThread!!.looper)
        tunnelHandler!!.post {
            // Tunnel setup is implemented by the Go networking engine binding.
            // Placeholder: keep the interface alive until stopped.
            Log.i(TAG, "tunnel thread running")
        }
    }

    private fun stopTunnel() {
        tunnelHandler?.let { it.looper.quitSafely() }
        tunnelThread = null
        tunnelHandler = null
    }

    private fun buildNotification(): android.app.Notification {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            val channel = android.app.NotificationChannel(
                CHANNEL_ID,
                "WARP VPN",
                android.app.NotificationManager.IMPORTANCE_LOW
            )
            (getSystemService(android.content.Context.NOTIFICATION_SERVICE) as android.app.NotificationManager)
                .createNotificationChannel(channel)
        }
        val stopIntent = Intent(this, WarpVpnService::class.java).apply { action = "STOP_VPN" }
        val pending = PendingIntent.getService(
            this, 0, stopIntent, PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_CANCEL_CURRENT
        )
        return NotificationCompat.Builder(this, CHANNEL_ID)
            .setContentTitle(getString(R.string.app_name))
            .setContentText(getString(R.string.vpn_status_connected))
            .setOngoing(true)
            .setContentIntent(pending)
            .setSmallIcon(android.R.drawable.ic_dialog_info)
            .build()
    }
}
