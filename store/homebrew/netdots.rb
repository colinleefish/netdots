cask "netdots" do
  version "0.1.3"
  sha256 "0add4349056c8601fe8b97975007cdbf4c5e7c5f2bc2546e53f1ba8838d93a1f"

  url "https://github.com/colinleefish/netdots/releases/download/v#{version}/NetDots-#{version}-macOS.zip"
  name "NetDots"
  desc "Nine-slot network status grid for the menu bar"
  homepage "https://github.com/colinleefish/netdots"

  livecheck do
    url :url
    strategy :github_latest
  end

  depends_on macos: :ventura
  depends_on arch: :arm64

  app "NetDots.app"

  zap trash: [
    "~/Library/Application Support/NetDots",
    "~/Library/Caches/NetDots",
    "~/Library/LaunchAgents/com.colinleefish.netdots.plist",
  ]
end
