package com.howzat.app;

import android.content.ContentResolver;
import android.content.ContentValues;
import android.content.Intent;
import android.graphics.Color;
import android.net.Uri;
import android.provider.MediaStore;
import android.util.Base64;
import android.view.WindowManager;
import android.webkit.JavascriptInterface;
import android.widget.Toast;
import java.io.IOException;
import java.io.OutputStream;

public final class Phone {
    private final MainActivity app;
    private final Voice voice;

    Phone(MainActivity app, Voice voice) {
        this.app = app;
        this.voice = voice;
    }

    @JavascriptInterface
    public void share(String url, String title) {
        Intent send = new Intent(Intent.ACTION_SEND)
                .setType("text/plain")
                .putExtra(Intent.EXTRA_SUBJECT, title)
                .putExtra(Intent.EXTRA_TEXT, url);
        app.open(Intent.createChooser(send, title));
    }

    @JavascriptInterface
    public void keep(String name, String type, String base64, boolean share) {
        Uri file;
        try {
            file = write(name, type, Base64.decode(base64, Base64.DEFAULT));
        } catch (IOException | IllegalArgumentException | IllegalStateException failed) {
            say(R.string.not_saved);
            return;
        }
        if (!share) {
            say(R.string.saved);
            return;
        }
        Intent send = new Intent(Intent.ACTION_SEND)
                .setType(type)
                .putExtra(Intent.EXTRA_STREAM, file)
                .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);
        app.open(Intent.createChooser(send, name));
    }

    @JavascriptInterface
    public void awake(boolean on) {
        app.runOnUiThread(() -> {
            if (on) app.getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
            else app.getWindow().clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        });
    }

    @JavascriptInterface
    public void paper(String color) {
        try {
            int paper = Color.parseColor(color.length() == 4 ? color.replaceAll("[^#]", "$0$0") : color);
            app.runOnUiThread(() -> app.paint(paper));
        } catch (IllegalArgumentException unknown) {
            return;
        }
    }

    @JavascriptInterface
    public void speak(String text) {
        voice.say(text);
    }

    @JavascriptInterface
    public void hush() {
        voice.hush();
    }

    @JavascriptInterface
    public boolean canMove() {
        return !Server.builtIn();
    }

    @JavascriptInterface
    public void move() {
        if (canMove()) app.runOnUiThread(app::askServer);
    }

    private Uri write(String name, String type, byte[] body) throws IOException {
        ContentResolver files = app.getContentResolver();
        ContentValues about = new ContentValues();
        about.put(MediaStore.Downloads.DISPLAY_NAME, name);
        about.put(MediaStore.Downloads.MIME_TYPE, type);
        Uri file = files.insert(MediaStore.Downloads.EXTERNAL_CONTENT_URI, about);
        if (file == null) throw new IOException("no place to save");
        try (OutputStream out = files.openOutputStream(file)) {
            if (out == null) throw new IOException("no file to write");
            out.write(body);
        }
        return file;
    }

    private void say(int text) {
        app.runOnUiThread(() -> Toast.makeText(app, text, Toast.LENGTH_LONG).show());
    }
}
