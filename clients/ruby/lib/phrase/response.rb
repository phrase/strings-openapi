module Phrase
  class Response
    attr_reader :data, :current_page, :per_page, :previous_page, :total_count, :total_pages

    def initialize(data, headers)
      @data = data
      @paginated = false
      @next_page = nil

      link_headers = headers["link"]
      if link_headers
        @paginated = true
        parsed_links = LinkHeaderParser.parse(link_headers, base_uri: 'https://api.phrase.com').group_by_relation_type
        next_page_link = parsed_links["next"]&.first
        if next_page_link
          @next_page = CGI.parse(URI.parse(next_page_link.target_uri).query)["page"]&.first&.to_i
        end
      end

      parse_pagination_header(headers["pagination"])
    end

    def method_missing(method, *args, &block)
      if data.respond_to?(method)
        data.send(method, *args, &block)
      else
        super
      end
    end

    def next_page
      @next_page
    end

    def next_page?
      paginated? && !next_page.nil?
    end

    def paginated?
      @paginated
    end

    private

    # Non-GET list endpoints (e.g. search) send only the Pagination header, no Link header.
    def parse_pagination_header(header)
      pagination = JSON.parse(header.to_s)
      # Ignore headers without page info, e.g. {"total_count":n,"affected":n} from batch endpoints
      return unless pagination.is_a?(Hash) && pagination["current_page"].is_a?(Integer)

      @paginated = true
      @current_page, @per_page, @previous_page, @total_count, @total_pages, next_page =
        pagination.values_at("current_page", "current_per_page", "previous_page", "total_count", "total_pages_count", "next_page")
                  .map { |value| value if value.is_a?(Integer) }
      @next_page ||= next_page
    rescue JSON::ParserError
      # missing or invalid header
    end
  end
end
