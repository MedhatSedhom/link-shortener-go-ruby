# frozen_string_literal: true

require "json"
require "net/http"
require "uri"

# Thin HTTP client for the Go shortener API.
class ShortenerClient
  class Error < StandardError; end

  def initialize(base_url)
    @base = URI(base_url)
  end

  def list
    request(Net::HTTP::Get.new(path("/api/links")))
  end

  def create(url:, code: nil)
    req = Net::HTTP::Post.new(path("/api/links"), "Content-Type" => "application/json")
    body = { url: url }
    body[:code] = code unless code.to_s.strip.empty?
    req.body = JSON.generate(body)
    request(req)
  end

  def delete(code)
    request(Net::HTTP::Delete.new(path("/api/links/#{URI.encode_www_form_component(code)}")))
  end

  private

  def path(p) = URI.join(@base, p).request_uri

  def request(req)
    res = Net::HTTP.start(@base.host, @base.port, use_ssl: @base.scheme == "https",
                                                  open_timeout: 3, read_timeout: 5) { |http| http.request(req) }
    data = res.body.to_s.empty? ? nil : JSON.parse(res.body)
    raise Error, (data.is_a?(Hash) && data["error"]) || "API error #{res.code}" unless res.is_a?(Net::HTTPSuccess)

    data
  rescue SystemCallError, Net::OpenTimeout, Net::ReadTimeout, JSON::ParserError => e
    raise Error, "shortener service unavailable (#{e.class})"
  end
end
