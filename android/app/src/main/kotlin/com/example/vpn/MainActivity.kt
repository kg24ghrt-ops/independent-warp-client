package com.example.vpn

import android.app.PendingIntent
import android.content.Intent
import android.net.VpnService
import android.os.Build
import android.os.Bundle
import android.os.Handler
import android.os.HandlerThread
import android.view.View
import android.widget.Button
import android.widget.TextView
import android.widget.Toast
import androidx.appcompat.app.AppCompatActivity
import com.example.vpn.R

class MainActivity : AppCompatActivity() {

    private companion object {
        const val REQUEST_VPN_PERMISSION = 1
    }

    private lateinit var statusView: TextView
    private lateinit var connectButton: Button

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContentView(R.layout.activity_main)

        statusView = findViewById(R.id.status)
        connectButton = findViewById(R.id.connect_button)

        connectButton.setOnClickListener { onConnectClicked() }
        updateUI()
    }

    override fun onResume() {
        super.onResume()
        updateUI()
    }

    private fun onConnectClicked() {
        if (VpnService.isPrepared(this)) {
            toggleVpn()
        } else {
            val intent = Intent(VpnService.ACTION_VPN_SERVICE)
            startActivityForResult(intent, REQUEST_VPN_PERMISSION)
        }
    }

    private fun toggleVpn() {
        val intent = Intent(this, WarpVpnService::class.java)
        if (isServiceRunning()) {
            stopService(intent)
        } else {
            if (startService(intent) == null) {
                Toast.makeText(this, getString(R.string.vpn_error, "could not start service"), Toast.LENGTH_LONG).show()
            }
        }
        updateUI()
    }

    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        super.onActivityResult(requestCode, resultCode, data)
        if (requestCode == REQUEST_VPN_PERMISSION) {
            if (resultCode == android.app.Activity.RESULT_OK) {
                toggleVpn()
            } else {
                statusView.text = getString(R.string.vpn_permission_denied)
                connectButton.text = getString(R.string.vpn_connect)
            }
        }
    }

    private fun isServiceRunning(): Boolean {
        return connectButton.text.toString() == getString(R.string.vpn_disconnect)
    }

    private fun updateUI() {
        val prepared = VpnService.isPrepared(this)
        connectButton.isEnabled = prepared
        if (!prepared) {
            statusView.text = getString(R.string.vpn_status_preparing)
            connectButton.text = getString(R.string.vpn_connect)
            return
        }
        if (isServiceRunning()) {
            statusView.text = getString(R.string.vpn_status_connected)
            connectButton.text = getString(R.string.vpn_disconnect)
        } else {
            statusView.text = getString(R.string.vpn_status_disconnected)
            connectButton.text = getString(R.string.vpn_connect)
        }
    }
}
