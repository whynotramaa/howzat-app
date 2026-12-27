plugins {
    id("com.android.application")
}

val server = providers.gradleProperty("server").orElse("").get()
val release = providers.gradleProperty("release").orElse("0.1.0").get()
val keystore = providers.environmentVariable("HOWZAT_KEYSTORE").orNull
val screens = layout.buildDirectory.dir("screens")

val copyScreens by tasks.registering(Sync::class) {
    from("../../web/dist") {
        exclude("**/*.br", "**/*.gz", "sw.js", "manifest.webmanifest")
        into("www")
    }
    into(screens)
}

android {
    namespace = "com.howzat.app"
    compileSdk = 36
    buildToolsVersion = "36.0.0"

    defaultConfig {
        applicationId = "com.howzat.app"
        minSdk = 29
        targetSdk = 36
        versionName = release
        versionCode = release.split(".").fold(0) { sum, part -> sum * 1000 + part.toInt() }
        buildConfigField("String", "SERVER", "\"$server\"")
    }

    buildFeatures { buildConfig = true }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    sourceSets["main"].assets.srcDir(screens)

    if (keystore != null) {
        signingConfigs.create("release") {
            storeFile = file(keystore)
            storePassword = System.getenv("HOWZAT_KEYSTORE_PASSWORD")
            keyAlias = "howzat"
            keyPassword = System.getenv("HOWZAT_KEYSTORE_PASSWORD")
        }
    }

    buildTypes.named("release") {
        isMinifyEnabled = true
        proguardFiles("keep.pro")
        signingConfig = signingConfigs.findByName("release")
    }
}

tasks.named("preBuild") { dependsOn(copyScreens) }
