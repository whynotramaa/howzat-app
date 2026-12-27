package com.howzat.app;

import android.app.Activity;
import android.app.AlertDialog;
import android.content.ActivityNotFoundException;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.graphics.Color;
import android.graphics.Insets;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.text.InputType;
import android.view.View;
import android.view.WindowInsets;
import android.view.WindowInsetsController;
import android.webkit.CookieManager;
import android.webkit.RenderProcessGoneDetail;
import android.webkit.WebResourceRequest;
import android.webkit.WebResourceResponse;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.EditText;
import android.widget.FrameLayout;
import android.widget.Toast;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

public final class MainActivity extends Activity {
    private final ExecutorService background = Executors.newSingleThreadExecutor();
    private Server server;
    private Voice voice;
    private FrameLayout frame;
    private WebView view;
    private Browser browser;

    @Override
    protected void onCreate(Bundle state) {
        super.onCreate(state);
        server = new Server(this);
        voice = new Voice(this);
        frame = new FrameLayout(this);
        frame.setOnApplyWindowInsetsListener((host, insets) -> keepClear(insets));
        setContentView(frame);
        paint(getColor(R.color.paper));
        if (server.origin().isEmpty()) askServer();
        else show(state);
    }

    private void show(Bundle state) {
        close();
        Screens screens = new Screens(getAssets(), server.origin());
        browser = new Browser(this, screens);
        view = new WebView(this);
        view.setBackgroundColor(Color.TRANSPARENT);
        WebSettings settings = view.getSettings();
        settings.setJavaScriptEnabled(true);
        settings.setDomStorageEnabled(true);
        settings.setMediaPlaybackRequiresUserGesture(false);
        settings.setAllowFileAccess(false);
        settings.setAllowContentAccess(false);
        settings.setTextZoom(100);
        view.addJavascriptInterface(new Phone(this, voice), "howzatPhone");
        view.setWebChromeClient(browser);
        view.setWebViewClient(client(screens));
        frame.addView(view);
        if (state == null || view.restoreState(state) == null) view.loadUrl(server.origin() + "/");
    }

    private WebViewClient client(Screens screens) {
        return new WebViewClient() {
            @Override
            public WebResourceResponse shouldInterceptRequest(WebView from, WebResourceRequest request) {
                return screens.answer(request);
            }

            @Override
            public boolean shouldOverrideUrlLoading(WebView from, WebResourceRequest request) {
                if (screens.owns(request.getUrl())) return false;
                open(new Intent(Intent.ACTION_VIEW, request.getUrl()));
                return true;
            }

            @Override
            public boolean onRenderProcessGone(WebView from, RenderProcessGoneDetail detail) {
                show(null);
                return true;
            }
        };
    }

    private void close() {
        if (view == null) return;
        frame.removeView(view);
        view.destroy();
        view = null;
    }

    void askServer() {
        EditText address = new EditText(this);
        address.setInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_URI);
        address.setHint(R.string.server_hint);
        address.setText(server.origin());
        AlertDialog dialog = new AlertDialog.Builder(this)
                .setTitle(R.string.server_title)
                .setMessage(R.string.server_help)
                .setView(address)
                .setPositiveButton(R.string.server_open, null)
                .setCancelable(view != null)
                .create();
        dialog.show();
        View open = dialog.getButton(AlertDialog.BUTTON_POSITIVE);
        open.setOnClickListener(button -> {
            String origin = Server.tidy(address.getText().toString());
            if (origin.isEmpty()) {
                address.setError(getString(R.string.server_invalid));
                return;
            }
            open.setEnabled(false);
            dialog.setMessage(getString(R.string.server_checking));
            background.execute(() -> {
                boolean found = Server.answers(origin);
                runOnUiThread(() -> {
                    if (isDestroyed()) return;
                    if (found) {
                        dialog.dismiss();
                        server.choose(origin);
                        show(null);
                        return;
                    }
                    open.setEnabled(true);
                    dialog.setMessage(getString(R.string.server_help));
                    address.setError(getString(R.string.server_missing));
                });
            });
        });
    }

    private WindowInsets keepClear(WindowInsets insets) {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
            Insets edge = insets.getInsets(
                    WindowInsets.Type.systemBars() | WindowInsets.Type.displayCutout() | WindowInsets.Type.ime());
            frame.setPadding(edge.left, edge.top, edge.right, edge.bottom);
            return WindowInsets.CONSUMED;
        }
        frame.setPadding(
                insets.getSystemWindowInsetLeft(),
                insets.getSystemWindowInsetTop(),
                insets.getSystemWindowInsetRight(),
                insets.getSystemWindowInsetBottom());
        return insets.consumeSystemWindowInsets();
    }

    void paint(int paper) {
        frame.setBackgroundColor(paper);
        getWindow().setStatusBarColor(paper);
        getWindow().setNavigationBarColor(paper);
        boolean light = Color.luminance(paper) > 0.5f;
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
            int bars = WindowInsetsController.APPEARANCE_LIGHT_STATUS_BARS
                    | WindowInsetsController.APPEARANCE_LIGHT_NAVIGATION_BARS;
            getWindow().getInsetsController().setSystemBarsAppearance(light ? bars : 0, bars);
            return;
        }
        int bars = View.SYSTEM_UI_FLAG_LIGHT_STATUS_BAR | View.SYSTEM_UI_FLAG_LIGHT_NAVIGATION_BAR;
        frame.setSystemUiVisibility(light ? bars : 0);
    }

    void open(Intent intent) {
        runOnUiThread(() -> {
            try {
                startActivity(intent);
            } catch (ActivityNotFoundException nobody) {
                Toast.makeText(this, R.string.no_app, Toast.LENGTH_LONG).show();
            }
        });
    }

    boolean pick(Intent intent, int code) {
        try {
            startActivityForResult(intent, code);
            return true;
        } catch (ActivityNotFoundException nobody) {
            Toast.makeText(this, R.string.no_app, Toast.LENGTH_LONG).show();
            return false;
        }
    }

    @Override
    protected void onActivityResult(int code, int result, Intent data) {
        super.onActivityResult(code, result, data);
        if (code != Browser.PICK_FILE || browser == null) return;
        Uri file = result == RESULT_OK && data != null ? data.getData() : null;
        browser.picked(file);
    }

    @Override
    public void onRequestPermissionsResult(int code, String[] names, int[] answers) {
        super.onRequestPermissionsResult(code, names, answers);
        if (code != Browser.ASK_MICROPHONE || browser == null) return;
        browser.microphone(answers.length > 0 && answers[0] == PackageManager.PERMISSION_GRANTED);
    }

    @Override
    public void onBackPressed() {
        if (view == null) {
            super.onBackPressed();
            return;
        }
        view.evaluateJavascript("window.howzatBack?.() ?? false", closed -> {
            if ("true".equals(closed) || view == null) return;
            if (view.canGoBack()) view.goBack();
            else moveTaskToBack(true);
        });
    }

    @Override
    protected void onSaveInstanceState(Bundle state) {
        super.onSaveInstanceState(state);
        if (view != null) view.saveState(state);
    }

    @Override
    protected void onPause() {
        super.onPause();
        CookieManager.getInstance().flush();
    }

    @Override
    protected void onDestroy() {
        background.shutdown();
        voice.close();
        close();
        super.onDestroy();
    }
}
