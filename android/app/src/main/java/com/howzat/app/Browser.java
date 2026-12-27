package com.howzat.app;

import android.Manifest;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.net.Uri;
import android.webkit.MimeTypeMap;
import android.webkit.PermissionRequest;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebView;
import java.util.Arrays;
import java.util.Objects;

final class Browser extends WebChromeClient {
    static final int PICK_FILE = 1;
    static final int ASK_MICROPHONE = 2;

    private final MainActivity app;
    private final Screens screens;
    private ValueCallback<Uri[]> picking;
    private PermissionRequest listening;

    Browser(MainActivity app, Screens screens) {
        this.app = app;
        this.screens = screens;
    }

    @Override
    public void onPermissionRequest(PermissionRequest request) {
        boolean sound = Arrays.equals(request.getResources(), new String[] {PermissionRequest.RESOURCE_AUDIO_CAPTURE});
        if (!sound || !screens.owns(request.getOrigin())) {
            request.deny();
            return;
        }
        if (app.checkSelfPermission(Manifest.permission.RECORD_AUDIO) == PackageManager.PERMISSION_GRANTED) {
            request.grant(request.getResources());
            return;
        }
        listening = request;
        app.requestPermissions(new String[] {Manifest.permission.RECORD_AUDIO}, ASK_MICROPHONE);
    }

    void microphone(boolean allowed) {
        if (listening == null) return;
        if (allowed) listening.grant(listening.getResources());
        else listening.deny();
        listening = null;
    }

    @Override
    public boolean onShowFileChooser(WebView view, ValueCallback<Uri[]> chosen, FileChooserParams wanted) {
        picked(null);
        picking = chosen;
        String[] types = Arrays.stream(wanted.getAcceptTypes())
                .flatMap(list -> Arrays.stream(list.split(",")))
                .map(Browser::mime)
                .filter(Objects::nonNull)
                .toArray(String[]::new);
        Intent pick = new Intent(Intent.ACTION_OPEN_DOCUMENT)
                .addCategory(Intent.CATEGORY_OPENABLE)
                .setType("*/*");
        if (types.length > 0) pick.putExtra(Intent.EXTRA_MIME_TYPES, types);
        if (!app.pick(pick, PICK_FILE)) picked(null);
        return true;
    }

    void picked(Uri file) {
        if (picking == null) return;
        picking.onReceiveValue(file == null ? null : new Uri[] {file});
        picking = null;
    }

    private static String mime(String accept) {
        String type = accept.trim();
        if (type.contains("/")) return type;
        return type.startsWith(".") ? MimeTypeMap.getSingleton().getMimeTypeFromExtension(type.substring(1)) : null;
    }
}
