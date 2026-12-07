Barcode printer reprinting damaged barcodes.
Task: find the fewest instructions that reproduce each barcode, and sum them.

Colors - red (r), orange (o), yellow (y), green (g), blue (b), and violet (v).
An illegible color is written `?` and can be printed as any color.

The printer repeats its instructions until the barcode's length is reached, then cuts off the rest.
Instructions `rgb` print `rgbrgbrgbr` for a barcode of length 10, so the instruction count is 3.

```
barcode    min. instruction count   example instructions
rgbrgbrgbr 3                        rgb
?rv        2                        vr
o??v???y   5                        ovyvo
??bg?v??   4                        bvbg
??b?????   1                        b
???        1                        r
```

Total for the example: 3 + 2 + 5 + 4 + 1 + 1 = 16
