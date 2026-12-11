package main

import (
	"fmt"
	"os"
	"strings"

	"morning30/internal/brand"
)

func writeAndroidForeground() {
	// At 108 dp the mark is 56 dp across: inside Android's 66 dp safe zone,
	// including the round ends of the sun's rays.
	var out strings.Builder
	out.WriteString(`<?xml version="1.0" encoding="utf-8"?>
<!-- Generated from internal/brand by go run ./cmd/genicons. -->
<vector xmlns:android="http://schemas.android.com/apk/res/android"
    android:width="108dp" android:height="108dp"
    android:viewportWidth="150" android:viewportHeight="150">
    <group android:translateX="25" android:translateY="25">
`)
	for _, ray := range brand.RayList() {
		fmt.Fprintf(&out, `        <path android:strokeColor="%s" android:strokeWidth="%g" android:strokeLineCap="round"
            android:pathData="M%.2f,%.2f L%.2f,%.2f"/>
`, ray.Color, brand.RayWidth, ray.X1, ray.Y1, ray.X2, ray.Y2)
	}
	r := brand.SunR
	fmt.Fprintf(&out, `        <path android:fillColor="%s"
            android:pathData="M%g,%g a%g,%g 0,1 0 %g,0 a%g,%g 0,1 0 -%g,0 Z"/>
    </group>
</vector>
`, brand.Sun, brand.CenterXY-r, brand.CenterXY, r, r, 2*r, r, r, 2*r)
	for _, dst := range []string{
		"apps/android/app/src/main/res/drawable/ic_launcher_foreground.xml",
		"apps/flutter/android/app/src/main/res/drawable/ic_launcher_foreground.xml",
	} {
		if err := os.WriteFile(dst, []byte(out.String()), 0o644); err != nil {
			panic(err)
		}
	}
}
