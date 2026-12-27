package com.howzat.app;

import android.content.Context;
import android.content.SharedPreferences;
import android.net.Uri;
import java.io.IOException;
import java.net.HttpURLConnection;
import java.net.URL;

final class Server {
    private static final String KEY = "server";
    private static final int PATIENCE = 15_000;

    private final SharedPreferences saved;

    Server(Context context) {
        saved = context.getSharedPreferences("howzat", Context.MODE_PRIVATE);
    }

    static boolean builtIn() {
        return !BuildConfig.SERVER.isEmpty();
    }

    String origin() {
        return builtIn() ? BuildConfig.SERVER : saved.getString(KEY, "");
    }

    void choose(String origin) {
        saved.edit().putString(KEY, origin).apply();
    }

    static String tidy(String typed) {
        String text = typed.trim();
        Uri url = Uri.parse(text.contains("://") ? text : "https://" + text);
        String host = url.getHost();
        if (host == null || host.isEmpty() || url.getUserInfo() != null) return "";
        boolean safe = "https".equals(url.getScheme());
        boolean here = "http".equals(url.getScheme()) && host.equals("localhost");
        if (!safe && !here) return "";
        String port = url.getPort() < 0 ? "" : ":" + url.getPort();
        return url.getScheme() + "://" + host.toLowerCase(java.util.Locale.ROOT) + port;
    }

    static boolean answers(String origin) {
        try {
            HttpURLConnection call = (HttpURLConnection) new URL(origin + "/api/v1/app").openConnection();
            call.setConnectTimeout(PATIENCE);
            call.setReadTimeout(PATIENCE);
            call.setInstanceFollowRedirects(false);
            try {
                String type = call.getContentType();
                return call.getResponseCode() == 200 && type != null && type.startsWith("application/json");
            } finally {
                call.disconnect();
            }
        } catch (IOException unreachable) {
            return false;
        }
    }
}
