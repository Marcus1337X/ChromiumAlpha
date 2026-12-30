using System;
using System.Drawing;
using System.Runtime.InteropServices;
using System.Windows.Forms;

public class PreviewWindow
{
    [StructLayout(LayoutKind.Sequential)]
    struct Rect { public int Left, Top, Right, Bottom; }

    [DllImport("user32.dll")] static extern int GetWindowLong(IntPtr hwnd, int index);
    [DllImport("user32.dll")] static extern int SetWindowLong(IntPtr hwnd, int index, int value);
    [DllImport("user32.dll")] static extern bool GetWindowRect(IntPtr hwnd, out Rect rect);
    [DllImport("user32.dll")] static extern IntPtr FindWindowEx(IntPtr hwnd, IntPtr after, string name, IntPtr title);
    [DllImport("user32.dll")] static extern bool SetWindowPos(IntPtr hwnd, IntPtr order, int x, int y, int width, int height, int flags);
    [DllImport("user32.dll")] static extern int SetWindowRgn(IntPtr hwnd, IntPtr region, bool redraw);
    [DllImport("user32.dll")] static extern int GetWindowRgnBox(IntPtr hwnd, out Rect rect);
    [DllImport("user32.dll")] static extern bool IsIconic(IntPtr hwnd);
    [DllImport("gdi32.dll")] static extern bool DeleteObject(IntPtr obj);
    [DllImport("gdi32.dll")] static extern IntPtr CreateRoundRectRgn(int x, int y, int right, int bottom, int w, int h);
    [DllImport("user32.dll")] static extern bool ShowWindow(IntPtr hwnd, int command);
    [DllImport("dwmapi.dll")] static extern int DwmSetWindowAttribute(IntPtr hwnd, int attribute, ref int value, int size);

    readonly IntPtr hwnd;
    readonly Padding frame;
    Rectangle normal;
    Size size;
    public bool Maximized { get; private set; }

    public PreviewWindow(IntPtr handle)
    {
        hwnd = handle;
        int disableFrame = 1; // DWMNCRP_DISABLED
        DwmSetWindowAttribute(hwnd, 2, ref disableFrame, sizeof(int));
        const int style = -16, resizeFrame = 0x40000;
        SetWindowLong(hwnd, style, GetWindowLong(hwnd, style) & ~resizeFrame);
        SetWindowPos(hwnd, IntPtr.Zero, 0, 0, 0, 0, 0x27); // SWP_FRAMECHANGED

        // Edge draws its own caption. Measure the web surface after removing the resize frame.
        var view = FindWindowEx(hwnd, IntPtr.Zero, "Chrome_RenderWidgetHostHWND", IntPtr.Zero);
        Rect outer, inner;
        if (view == IntPtr.Zero || !GetWindowRect(hwnd, out outer) || !GetWindowRect(view, out inner))
            throw new InvalidOperationException("Cannot locate the Edge web surface.");
        frame = new Padding(inner.Left - outer.Left, inner.Top - outer.Top,
                            outer.Right - inner.Right, outer.Bottom - inner.Bottom);
        var area = Screen.FromHandle(hwnd).WorkingArea;
        normal = new Rectangle(area.Left + (area.Width - 1024) / 2, area.Top + (area.Height - 640) / 2, 1024, 640);
        Place(normal);
    }

    void Place(Rectangle bounds)
    {
        SetWindowPos(hwnd, IntPtr.Zero, bounds.X - frame.Left, bounds.Y - frame.Top,
                     bounds.Width + frame.Horizontal, bounds.Height + frame.Vertical, 4);
        size = bounds.Size;
        UpdateFrame();
    }

    // Edge recreates its native frame when restored from the taskbar.
    public void UpdateFrame()
    {
        if (IsIconic(hwnd)) return;
        Rect clip;
        GetWindowRgnBox(hwnd, out clip);
        int right = frame.Left + size.Width, bottom = frame.Top + size.Height;
        if (clip.Top == frame.Top && clip.Right == right && clip.Bottom == bottom) return;
        int diameter = Maximized ? 0 : 16;
        var region = CreateRoundRectRgn(frame.Left, frame.Top, right + 1, bottom + 1, diameter, diameter);
        if (SetWindowRgn(hwnd, region, true) == 0) DeleteObject(region);
    }

    public void Toggle()
    {
        if (!Maximized)
        {
            Rect rect;
            GetWindowRect(hwnd, out rect);
            normal.Location = new Point(rect.Left + frame.Left, rect.Top + frame.Top);
        }
        Maximized = !Maximized;
        Place(Maximized ? Screen.FromHandle(hwnd).WorkingArea : normal);
    }

    public void Minimize() { ShowWindow(hwnd, 6); }

    public void Drag()
    {
        if (Maximized) return;
        Rect rect;
        GetWindowRect(hwnd, out rect);
        var start = Cursor.Position;
        while (Control.MouseButtons == MouseButtons.Left)
        {
            var point = Cursor.Position;
            SetWindowPos(hwnd, IntPtr.Zero, rect.Left + point.X - start.X,
                         rect.Top + point.Y - start.Y, 0, 0, 5);
            System.Threading.Thread.Sleep(10);
        }
    }
}
