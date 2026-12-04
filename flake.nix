{
  description = "tmux session manager with fzf";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs =
    { self, nixpkgs }:
    let
      systems = [
        "aarch64-darwin"
        "x86_64-darwin"
        "aarch64-linux"
        "x86_64-linux"
      ];
      forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
      # A flake can't see the release tag, so the commit identifies the build instead.
      version = self.shortRev or self.dirtyShortRev or "dirty";
    in
    {
      packages = forAllSystems (pkgs: {
        default = pkgs.buildGoModule {
          pname = "tmux-sessionizer";
          inherit version;

          src = ./.;

          vendorHash = "sha256-ArNH8Vteee0AbcDyBEi4P9/hNUyX/BlvpscbmPYVHQc=";

          ldflags = [
            "-s"
            "-w"
            "-X main.version=${version}"
          ];

          # The module path ends in my-tmux-sessionizer, but the released binary is tmux-sessionizer.
          postInstall = ''
            mv $out/bin/my-tmux-sessionizer $out/bin/tmux-sessionizer
          '';

          nativeInstallCheckInputs = [ pkgs.versionCheckHook ];
          doInstallCheck = true;

          meta = {
            description = "tmux session manager with fzf";
            homepage = "https://github.com/tyzerrr/tmux-sessionizer";
            license = pkgs.lib.licenses.mit;
            mainProgram = "tmux-sessionizer";
          };
        };
      });

      # Pinned by flake.lock, so everyone gets the same go / golangci-lint instead of whatever is installed globally.
      devShells = forAllSystems (pkgs: {
        default = pkgs.mkShell {
          packages = [
            pkgs.go
            pkgs.golangci-lint
            pkgs.fzf
            pkgs.tmux
          ];
        };
      });

      # nix flake check only evaluates packages; listing it here makes the check build and test it.
      checks = forAllSystems (pkgs: {
        default = self.packages.${pkgs.stdenv.hostPlatform.system}.default;
      });
    };
}
